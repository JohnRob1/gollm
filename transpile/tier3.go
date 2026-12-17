package transpile

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	// DefaultTier3Model is the default local code-generation model used when
	// Tier 3 fallback is enabled without an explicit model override.
	DefaultTier3Model = "qwen3:4b-instruct-2507-q4_K_M"

	// DefaultTier3Endpoint is the default OpenAI-compatible chat completions endpoint.
	DefaultTier3Endpoint = "http://127.0.0.1:11434/v1/chat/completions"

	defaultTier3MaxTokens = 512
	defaultTier3Timeout   = 30 * time.Second
	tier3ReviewPrefix     = "// gollm:tier3-review"
)

// Tier3Request carries the minimal, surgical context needed for Tier 3 code generation.
type Tier3Request struct {
	Filename     string
	Model        string
	Source       string
	Diagnostic   string
	Resolved     []string
	SystemPrompt string
	UserPrompt   string
}

// Tier3Generator generates explicit plain Go source when Tier 1/Tier 2 decision
// models fail closed.
type Tier3Generator interface {
	GenerateGo(ctx context.Context, req Tier3Request) (string, error)
}

// ChatTier3Generator invokes an OpenAI-compatible /v1/chat/completions endpoint
// (such as Ollama, vLLM, or llama.cpp) for Tier 3 code-generation fallback.
type ChatTier3Generator struct {
	Endpoint  string        // Defaults to GOLLM_TIER3_ENDPOINT or DefaultTier3Endpoint.
	Model     string        // Defaults to req.Model, GOLLM_TIER3_MODEL, GOLLM_GENERATOR_MODEL, or DefaultTier3Model.
	APIKey    string        // Optional; defaults to GOLLM_TIER3_API_KEY.
	MaxTokens int           // Defaults to 1024.
	Timeout   time.Duration // Defaults to 30s when ctx has no deadline.
	Client    *http.Client  // Optional HTTP client.
}

type chatCompletionRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Temperature float64       `json:"temperature"`
	MaxTokens   int           `json:"max_tokens"`
	Stream      bool          `json:"stream"`
	Think       bool          `json:"think"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatCompletionResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
	Message *chatMessage `json:"message,omitempty"`
}

// GenerateGo sends a deterministic (temperature=0, non-thinking) chat completion
// request and returns the raw model content.
func (g *ChatTier3Generator) GenerateGo(ctx context.Context, req Tier3Request) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	endpoint := strings.TrimSpace(g.Endpoint)
	if endpoint == "" {
		endpoint = envOr("GOLLM_TIER3_ENDPOINT", DefaultTier3Endpoint)
	}
	u, err := url.Parse(endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return "", fmt.Errorf("tier3 endpoint must be a valid HTTP(S) URL without userinfo or fragment")
	}

	model := strings.TrimSpace(req.Model)
	if model == "" {
		model = strings.TrimSpace(g.Model)
	}
	if model == "" {
		model = resolveTier3Model(Options{})
	}

	apiKey := g.APIKey
	if apiKey == "" {
		apiKey = os.Getenv("GOLLM_TIER3_API_KEY")
	}
	if strings.ContainsAny(apiKey, "\r\n") {
		return "", fmt.Errorf("tier3 API key must not contain newlines")
	}

	maxTokens := g.MaxTokens
	if maxTokens <= 0 {
		maxTokens = defaultTier3MaxTokens
	}

	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		timeout := g.Timeout
		if timeout <= 0 {
			timeout = defaultTier3Timeout
		}
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	payload := chatCompletionRequest{
		Model: model,
		Messages: []chatMessage{
			{Role: "system", Content: req.SystemPrompt},
			{Role: "user", Content: req.UserPrompt},
		},
		Temperature: 0,
		MaxTokens:   maxTokens,
		Stream:      false,
		Think:       false,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal tier3 request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("build tier3 request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	}

	client := g.Client
	if client == nil {
		client = &http.Client{}
	}
	resp, err := client.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("tier3 HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", fmt.Errorf("read tier3 response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("tier3 HTTP status %d", resp.StatusCode)
	}

	var decoded chatCompletionResponse
	if err := json.Unmarshal(respBody, &decoded); err != nil {
		return "", fmt.Errorf("decode tier3 JSON response: %w", err)
	}
	if len(decoded.Choices) > 0 && strings.TrimSpace(decoded.Choices[0].Message.Content) != "" {
		return decoded.Choices[0].Message.Content, nil
	}
	if decoded.Message != nil && strings.TrimSpace(decoded.Message.Content) != "" {
		return decoded.Message.Content, nil
	}
	return "", fmt.Errorf("tier3 response contained no generated content")
}

func tier3Enabled(opts Options) bool {
	return opts.Tier3Generator != nil || strings.TrimSpace(opts.Tier3Model) != ""
}

func isTier3Eligible(opts Options, res *Result, err error) bool {
	if err == nil || opts.Frozen || !tier3Enabled(opts) || res == nil {
		return false
	}
	msg := err.Error()
	if strings.Contains(msg, "stale gollm.lock entry") || strings.Contains(msg, "frozen mode forbids") {
		return false
	}
	return true
}

func resolveTier3Model(opts Options) string {
	if m := strings.TrimSpace(opts.Tier3Model); m != "" {
		return m
	}
	if chatGen, ok := opts.Tier3Generator.(*ChatTier3Generator); ok && strings.TrimSpace(chatGen.Model) != "" {
		return strings.TrimSpace(chatGen.Model)
	}
	return envOr("GOLLM_TIER3_MODEL", envOr("GOLLM_GENERATOR_MODEL", DefaultTier3Model))
}

func envOr(name, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(name)); v != "" {
		return v
	}
	return fallback
}

// buildTier3Prompt builds minimal-token system and user prompts containing only
// the .gollm source, the fail-closed diagnostic, and any already-resolved mappings.
func buildTier3Prompt(filename, modelName string, src []byte, diagErr error, traces []Trace, lf *Lockfile) (sysPrompt, userPrompt string, resolved []string) {
	if modelName == "" {
		modelName = DefaultTier3Model
	}
	sysPrompt = fmt.Sprintf(
		"Output ONLY valid Go source code for the requested file. "+
			"No markdown fences, no prose, no thinking tags, and NO extra comments other than the single review marker. "+
			"Copy the exact package name, imports, and all type/struct declarations verbatim without renaming or dropping any fields. "+
			"Replace every `from` expression with idiomatic explicit Go and put `// gollm:tier3-review (%s): decision models failed closed; verify generated mapping` above each replaced block. "+
			"Rules: (1) For `[]Dst from src` or `map[K]V from src`, ALWAYS loop over every element of `src` (never hardcode index 0). "+
			"(2) Convert pointers properly: dereference `*v` for `*T -> T`, and take address (`tmp := v; &tmp` or `&src.Field`) for `T -> *T`. "+
			"(3) Map every destination field to the closest unused semantic source field; NEVER substitute `nil` or `\"\"` when a compatible source field exists.",
		modelName,
	)

	seen := make(map[string]bool)
	for _, tr := range traces {
		if tr.Method == "deterministic" || tr.Method == "lockfile" || tr.Method == "model" {
			entry := fmt.Sprintf("%s -> %s", tr.Dest, tr.Selected)
			if tr.SrcType != "" {
				entry = fmt.Sprintf("%s (%s) -> %s", tr.Dest, tr.SrcType, tr.Selected)
			}
			if !seen[entry] {
				seen[entry] = true
				resolved = append(resolved, entry)
			}
		}
	}
	if len(resolved) == 0 && lf != nil && len(lf.Entries) > 0 {
		keys := make([]string, 0, len(lf.Entries))
		for k := range lf.Entries {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			resolved = append(resolved, fmt.Sprintf("%s = %s", k, lf.Entries[k]))
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "File: %s\n\n", filename)
	if diagErr != nil {
		fmt.Fprintf(&b, "Fail-closed diagnostic:\n%s\n\n", strings.TrimSpace(diagErr.Error()))
	}
	if len(resolved) > 0 {
		b.WriteString("Already-resolved mappings (preserve verbatim):\n")
		for _, r := range resolved {
			fmt.Fprintf(&b, "- %s\n", r)
		}
		b.WriteByte('\n')
	}
	b.WriteString("Source (.gollm):\n")
	b.Write(src)
	if len(src) > 0 && src[len(src)-1] != '\n' {
		b.WriteByte('\n')
	}

	return sysPrompt, b.String(), resolved
}

var thinkBlockRE = regexp.MustCompile(`(?is)<think>.*?</think>`)

// extractGoSource defensively strips <think>...</think> blocks and markdown code
// fences from LLM output so only Go source code remains.
func extractGoSource(raw string) string {
	s := thinkBlockRE.ReplaceAllString(raw, "")
	s = strings.TrimSpace(s)

	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	startIdx := -1
	endIdx := -1
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if startIdx == -1 {
			if strings.HasPrefix(trimmed, "```") {
				startIdx = i + 1
			}
			continue
		}
		if trimmed == "```" || strings.HasPrefix(trimmed, "```") {
			endIdx = i
			break
		}
	}
	if startIdx != -1 {
		if endIdx == -1 {
			endIdx = len(lines)
		}
		s = strings.Join(lines[startIdx:endIdx], "\n")
	}

	return strings.TrimSpace(s)
}

func runTier3Fallback(ctx context.Context, filename string, src []byte, opts Options, priorTraces []Trace, diagErr error) (*Result, error) {
	modelName := resolveTier3Model(opts)
	gen := opts.Tier3Generator
	if gen == nil {
		gen = &ChatTier3Generator{
			Endpoint: opts.Tier3Endpoint,
			Model:    modelName,
		}
	}

	sysPrompt, userPrompt, resolved := buildTier3Prompt(filename, modelName, src, diagErr, priorTraces, opts.Lockfile)
	req := Tier3Request{
		Filename:     filename,
		Model:        modelName,
		Source:       string(src),
		Diagnostic:   errString(diagErr),
		Resolved:     resolved,
		SystemPrompt: sysPrompt,
		UserPrompt:   userPrompt,
	}

	tr := buildTier3BaseTrace(filename, modelName, sysPrompt, userPrompt, priorTraces)
	tStart := time.Now()
	rawOut, genErr := gen.GenerateGo(ctx, req)
	tr.DurationMs = float64(time.Since(tStart).Microseconds()) / 1000.0

	traces := slices.Clone(priorTraces)
	if genErr != nil {
		tr.Selected = "rejected"
		traces = append(traces, tr)
		return &Result{Traces: traces}, fmt.Errorf("tier3 verification failed: generation error: %w", genErr)
	}

	finalSrc, verErr := verifyAndFinalizeTier3(filename, src, rawOut, modelName)
	if verErr != nil {
		tr.Selected = "rejected"
		traces = append(traces, tr)
		return &Result{Traces: traces}, verErr
	}

	tr.Selected = "verified"
	traces = append(traces, tr)
	return &Result{GoSource: finalSrc, Traces: traces}, nil
}

func buildTier3BaseTrace(filename, modelName, sysPrompt, userPrompt string, priorTraces []Trace) Trace {
	tr := Trace{
		Location:     filename,
		Dest:         filename,
		Method:       "tier3",
		Model:        modelName,
		State:        userPrompt,
		Instructions: sysPrompt,
	}
	for i := len(priorTraces) - 1; i >= 0; i-- {
		if priorTraces[i].Method == "rejected" {
			if priorTraces[i].Location != "" {
				tr.Location = priorTraces[i].Location
			}
			if priorTraces[i].Dest != "" {
				tr.Dest = priorTraces[i].Dest
			}
			tr.SrcType = priorTraces[i].SrcType
			tr.Candidates = slices.Clone(priorTraces[i].Candidates)
			break
		}
	}
	return tr
}

func verifyAndFinalizeTier3(filename string, origSrc []byte, rawOutput, modelName string) ([]byte, error) {
	cleaned := extractGoSource(rawOutput)
	if cleaned == "" {
		return nil, fmt.Errorf("tier3 verification failed: empty Go output")
	}

	// Reject any remaining .gollm `from` syntax before parsing.
	if _, _, hasLowered, err := lowerSource(filename, []byte(cleaned)); err != nil {
		return nil, fmt.Errorf("tier3 verification failed: %w", err)
	} else if hasLowered {
		return nil, fmt.Errorf("tier3 verification failed: output still contains unlowered 'from' construct")
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, cleaned, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("tier3 verification failed: parse: %w", err)
	}

	expectedPkg, affectedFuncs := inspectOriginalGollm(filename, origSrc)
	if expectedPkg != "" && file.Name.Name != expectedPkg {
		return nil, fmt.Errorf("tier3 verification failed: package changed from %q to %q", expectedPkg, file.Name.Name)
	}

	if bad := findSyntheticIdent(file); bad != "" {
		return nil, fmt.Errorf("tier3 verification failed: output still contains %s", bad)
	}

	formatted, err := format.Source([]byte(cleaned))
	if err != nil {
		return nil, fmt.Errorf("tier3 verification failed: gofmt: %w", err)
	}

	annotated, err := ensureTier3ReviewComment(filename, formatted, affectedFuncs, modelName)
	if err != nil {
		return nil, fmt.Errorf("tier3 verification failed: %w", err)
	}

	finalSrc := prependGeneratedHeader(annotated)
	if err := verifyPlainGo(filename, finalSrc); err != nil {
		return nil, fmt.Errorf("tier3 verification failed: type-check: %w", err)
	}
	return finalSrc, nil
}

func inspectOriginalGollm(filename string, origSrc []byte) (pkgName string, affectedFuncs map[string]bool) {
	affectedFuncs = make(map[string]bool)
	lowered, _, _, err := lowerSource(filename, origSrc)
	if err != nil {
		return "", affectedFuncs
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, lowered, 0)
	if err != nil {
		return "", affectedFuncs
	}
	pkgName = file.Name.Name
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		if findSyntheticIdent(fn.Body) != "" {
			affectedFuncs[fn.Name.Name] = true
		}
	}
	return pkgName, affectedFuncs
}

func findSyntheticIdent(node ast.Node) string {
	var found string
	ast.Inspect(node, func(n ast.Node) bool {
		if found != "" {
			return false
		}
		if id, ok := n.(*ast.Ident); ok {
			switch id.Name {
			case "__gollm_from__", "__gollm_adapt__", "__gollm_slice_adapt__":
				found = id.Name
				return false
			}
		}
		return true
	})
	return found
}

func ensureTier3ReviewComment(filename string, formatted []byte, affectedFuncs map[string]bool, modelName string) ([]byte, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, formatted, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parse formatted output: %w", err)
	}
	for _, cg := range file.Comments {
		for _, c := range cg.List {
			if strings.Contains(c.Text, "gollm:tier3-review") {
				return formatted, nil
			}
		}
	}

	if modelName == "" {
		modelName = DefaultTier3Model
	}
	marker := fmt.Sprintf("%s (%s): decision models failed closed; verify generated mapping\n", tier3ReviewPrefix, modelName)

	var offsets []int
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !affectedFuncs[fn.Name.Name] {
			continue
		}
		pos := fn.Pos()
		if fn.Doc != nil {
			pos = fn.Doc.Pos()
		}
		offsets = append(offsets, fset.Position(pos).Offset)
	}
	if len(offsets) == 0 {
		// Fall back to placing the review marker right before the first non-import declaration.
		for _, decl := range file.Decls {
			if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.IMPORT {
				continue
			}
			offsets = append(offsets, fset.Position(decl.Pos()).Offset)
			break
		}
		if len(offsets) == 0 && len(file.Decls) > 0 {
			offsets = append(offsets, fset.Position(file.Decls[0].Pos()).Offset)
		} else if len(offsets) == 0 {
			offsets = append(offsets, fset.Position(file.Name.End()).Offset+1)
		}
	}

	slices.Sort(offsets)
	out := slices.Clone(formatted)
	for i := len(offsets) - 1; i >= 0; i-- {
		off := offsets[i]
		if off < 0 || off > len(out) {
			continue
		}
		var buf bytes.Buffer
		buf.Write(out[:off])
		buf.WriteString(marker)
		buf.Write(out[off:])
		out = buf.Bytes()
	}

	reformatted, err := format.Source(out)
	if err != nil {
		return nil, fmt.Errorf("reformat annotated output: %w", err)
	}
	return reformatted, nil
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
