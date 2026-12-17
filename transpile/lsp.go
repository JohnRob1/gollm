package transpile

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

// CodeContext supplies codebase-derived documentation and usage evidence
// (from go/ast comments and optionally gopls LSP hover/references) without
// any hand-written prompt strings.
type CodeContext struct {
	astDocs   map[string]string // "StructName.FieldName" -> concise doc text
	lspClient *goplsClient
	fileURI   string
	fset      *token.FileSet
	fieldPos  map[string]token.Position // "StructName.FieldName" -> source position
}

// NewASTContext extracts concise field doc comments directly from a parsed Go AST.
func NewASTContext(fset *token.FileSet, file *ast.File, filename string) *CodeContext {
	cc := &CodeContext{
		astDocs:  make(map[string]string),
		fset:     fset,
		fieldPos: make(map[string]token.Position),
	}
	if filename != "" {
		if abs, err := filepath.Abs(filename); err == nil {
			cc.fileURI = "file://" + abs
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		ts, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}
		st, ok := ts.Type.(*ast.StructType)
		if !ok || st.Fields == nil {
			return true
		}
		structName := ts.Name.Name
		for _, field := range st.Fields.List {
			doc := cleanDocComment(field.Doc, field.Comment)
			for _, name := range field.Names {
				key := structName + "." + name.Name
				if fset != nil {
					cc.fieldPos[key] = fset.Position(name.Pos())
				}
				if doc != "" {
					cc.astDocs[key] = doc
				}
			}
		}
		return true
	})
	return cc
}

// FieldDoc returns concise documentation for StructName.FieldName, preferring
// zero-cost AST doc comments and falling back to gopls textDocument/hover when
// an LSP client is attached (e.g., for cross-package imported structs).
func (c *CodeContext) FieldDoc(ctx context.Context, structName, fieldName string) string {
	if c == nil {
		return ""
	}
	key := structName + "." + fieldName
	if doc := c.astDocs[key]; doc != "" {
		return doc
	}
	if c.lspClient != nil && c.fileURI != "" {
		if pos, ok := c.fieldPos[key]; ok && pos.Line > 0 {
			if hover, err := c.lspClient.Hover(ctx, c.fileURI, pos.Line-1, pos.Column-1); err == nil && hover != "" {
				c.astDocs[key] = hover
				return hover
			}
		}
	}
	return ""
}

// Close shuts down any attached gopls subprocess.
func (c *CodeContext) Close() {
	if c != nil && c.lspClient != nil {
		c.lspClient.Close()
		c.lspClient = nil
	}
}

func cleanDocComment(doc, lineComment *ast.CommentGroup) string {
	var parts []string
	if doc != nil {
		parts = append(parts, strings.TrimSpace(doc.Text()))
	}
	if lineComment != nil {
		parts = append(parts, strings.TrimSpace(lineComment.Text()))
	}
	joined := strings.Join(parts, " ")
	joined = strings.Join(strings.Fields(joined), " ")
	// Strip Go doc-style leading field name repetition if present and keep compact for 512-token models.
	const maxChars = 96
	if len(joined) > maxChars {
		joined = joined[:maxChars]
		if idx := strings.LastIndexByte(joined, ' '); idx > 40 {
			joined = joined[:idx]
		}
	}
	return joined
}

// goplsClient is a minimal JSON-RPC 2.0 stdio client for gopls.
type goplsClient struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	reader *bufio.Reader
	mu     sync.Mutex
	nextID atomic.Int64
}

func findGopls() string {
	if p, err := exec.LookPath("gopls"); err == nil {
		return p
	}
	if home, err := os.UserHomeDir(); err == nil {
		cand := filepath.Join(home, "go", "bin", "gopls")
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
	}
	return ""
}

// StartGopls launches a gopls subprocess for rootDir and performs the LSP handshake.
// Returns nil without error if gopls is not installed.
func StartGopls(ctx context.Context, rootDir string) (*goplsClient, error) {
	bin := findGopls()
	if bin == "" {
		return nil, nil
	}
	cmd := exec.CommandContext(ctx, bin, "serve")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	cl := &goplsClient{
		cmd:    cmd,
		stdin:  stdin,
		reader: bufio.NewReader(stdout),
	}
	absRoot, _ := filepath.Abs(rootDir)
	_, err = cl.call(ctx, "initialize", map[string]any{
		"processId": os.Getpid(),
		"rootUri":   "file://" + absRoot,
		"capabilities": map[string]any{
			"textDocument": map[string]any{
				"hover": map[string]any{"contentFormat": []string{"plaintext", "markdown"}},
			},
		},
	})
	if err != nil {
		cl.Close()
		return nil, err
	}
	_ = cl.notify("initialized", map[string]any{})
	return cl, nil
}

func (c *goplsClient) DidOpen(uri, content string) error {
	return c.notify("textDocument/didOpen", map[string]any{
		"textDocument": map[string]any{
			"uri":        uri,
			"languageId": "go",
			"version":    1,
			"text":       content,
		},
	})
}

func (c *goplsClient) Hover(ctx context.Context, uri string, line, character int) (string, error) {
	raw, err := c.call(ctx, "textDocument/hover", map[string]any{
		"textDocument": map[string]any{"uri": uri},
		"position":     map[string]any{"line": line, "character": character},
	})
	if err != nil || len(raw) == 0 || string(raw) == "null" {
		return "", err
	}
	var resp struct {
		Contents struct {
			Value string `json:"value"`
		} `json:"contents"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return "", err
	}
	return extractHoverDoc(resp.Contents.Value), nil
}

func extractHoverDoc(val string) string {
	// Strip fenced Go signature block and keep only the doc prose.
	lines := strings.Split(val, "\n")
	var prose []string
	inCode := false
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "```") {
			inCode = !inCode
			continue
		}
		if inCode || t == "" || strings.HasPrefix(t, "field ") || strings.HasPrefix(t, "var ") {
			continue
		}
		prose = append(prose, t)
	}
	joined := strings.Join(prose, " ")
	if len(joined) > 96 {
		joined = joined[:96]
	}
	return joined
}

func (c *goplsClient) Close() {
	if c == nil {
		return
	}
	_ = c.notify("exit", nil)
	_ = c.stdin.Close()
	_ = c.cmd.Process.Kill()
	_ = c.cmd.Wait()
}

func (c *goplsClient) notify(method string, params any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	payload, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"method":  method,
		"params":  params,
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(c.stdin, "Content-Length: %d\r\n\r\n%s", len(payload), payload)
	return err
}

func (c *goplsClient) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	id := c.nextID.Add(1)
	payload, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  method,
		"params":  params,
	})
	if err != nil {
		return nil, err
	}
	if _, err := fmt.Fprintf(c.stdin, "Content-Length: %d\r\n\r\n%s", len(payload), payload); err != nil {
		return nil, err
	}
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		msg, err := readLSPMessage(c.reader)
		if err != nil {
			return nil, err
		}
		var env struct {
			ID     *int64          `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(msg, &env); err != nil {
			continue
		}
		if env.ID == nil || *env.ID != id {
			continue // ignore server notifications
		}
		if env.Error != nil {
			return nil, fmt.Errorf("gopls %s: %s", method, env.Error.Message)
		}
		return env.Result, nil
	}
}

func readLSPMessage(r *bufio.Reader) ([]byte, error) {
	contentLen := -1
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = strings.TrimSpace(line)
		if line == "" {
			break
		}
		if v, ok := strings.CutPrefix(strings.ToLower(line), "content-length:"); ok {
			n, err := strconv.Atoi(strings.TrimSpace(v))
			if err == nil {
				contentLen = n
			}
		}
	}
	if contentLen < 0 {
		return nil, fmt.Errorf("invalid LSP frame: missing Content-Length")
	}
	buf := make([]byte, contentLen)
	if _, err := io.ReadFull(r, buf); err != nil {
		return nil, err
	}
	return bytes.TrimSpace(buf), nil
}
