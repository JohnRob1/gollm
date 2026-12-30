package transpile

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/printer"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

// CodeContext supplies codebase-derived documentation and usage evidence
// (from go/ast comments and optionally gopls LSP hover/references) without
// any hand-written prompt strings.
type fieldRefs struct {
	written []string
	used    []string
}

type lspLocation struct {
	URI   string `json:"uri"`
	Range struct {
		Start struct {
			Line      int `json:"line"`
			Character int `json:"character"`
		} `json:"start"`
	} `json:"range"`
}

// CodeContext supplies codebase-derived documentation and usage evidence
// (from go/ast comments, struct tags, in-file refs, and optionally gopls LSP
// hover/references) without any hand-written prompt strings.
type CodeContext struct {
	astDocs   map[string]string    // "StructName.FieldName" -> concise doc text
	astTags   map[string]string    // "StructName.FieldName" -> concise struct tags
	astRefs   map[string]fieldRefs // "StructName.FieldName" -> distilled write/use clues
	refLoaded map[string]bool      // whether gopls references were already queried
	fileLines map[string][]string  // cached file lines by URI for gopls references
	lspClient *goplsClient
	fileURI   string
	fset      *token.FileSet
	fieldPos  map[string]token.Position // "StructName.FieldName" -> source position
}

// NewASTContext extracts concise field doc comments, struct tags, and in-file
// write/use references directly from a parsed Go AST.
func NewASTContext(fset *token.FileSet, file *ast.File, filename string) *CodeContext {
	cc := &CodeContext{
		astDocs:   make(map[string]string),
		astTags:   make(map[string]string),
		astRefs:   make(map[string]fieldRefs),
		refLoaded: make(map[string]bool),
		fileLines: make(map[string][]string),
		fset:      fset,
		fieldPos:  make(map[string]token.Position),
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
			tag := cleanStructTag(field.Tag)
			for _, name := range field.Names {
				key := structName + "." + name.Name
				if fset != nil {
					cc.fieldPos[key] = fset.Position(name.Pos())
				}
				if doc != "" {
					cc.astDocs[key] = doc
				}
				if tag != "" {
					cc.astTags[key] = tag
				}
			}
		}
		return true
	})
	collectASTFieldRefs(fset, file, cc.astRefs)
	return cc
}

// FieldTag returns concise semantic struct tags (json/db/yaml/validate/gorm/sql)
// for StructName.FieldName extracted from the Go AST, or "" if none exist.
func (c *CodeContext) FieldTag(structName, fieldName string) string {
	if c == nil {
		return ""
	}
	return c.astTags[structName+"."+fieldName]
}

// FieldEvidence returns concise write-site and usage-site evidence for
// StructName.FieldName, combining zero-cost AST analysis with gopls
// textDocument/references when an LSP client is attached.
func (c *CodeContext) FieldEvidence(ctx context.Context, structName, fieldName string) (written, used string) {
	if c == nil {
		return "", ""
	}
	key := structName + "." + fieldName
	refs := c.astRefs[key]
	if c.lspClient != nil && c.fileURI != "" && !c.refLoaded[key] {
		c.refLoaded[key] = true
		if pos, ok := c.fieldPos[key]; ok && pos.Line > 0 {
			if locs, err := c.lspClient.References(ctx, c.fileURI, pos.Line-1, pos.Column-1); err == nil {
				for _, loc := range locs {
					lineText := c.readURILine(loc.URI, loc.Range.Start.Line)
					if lineText == "" {
						continue
					}
					w, u := classifyRefLine(lineText, fieldName)
					if w != "" {
						refs.written = addUniqueCompact(refs.written, w, 2)
					}
					if u != "" {
						refs.used = addUniqueCompact(refs.used, u, 2)
					}
					if len(refs.written) >= 2 && len(refs.used) >= 2 {
						break
					}
				}
				c.astRefs[key] = refs
			}
		}
	}
	return compactJoin(refs.written, 64), compactJoin(refs.used, 64)
}

func (c *CodeContext) readURILine(uri string, lineIdx int) string {
	if lineIdx < 0 {
		return ""
	}
	lines, ok := c.fileLines[uri]
	if !ok {
		path := strings.TrimPrefix(uri, "file://")
		data, err := os.ReadFile(path)
		if err != nil {
			c.fileLines[uri] = nil
			return ""
		}
		lines = strings.Split(string(data), "\n")
		c.fileLines[uri] = lines
	}
	if lineIdx >= len(lines) {
		return ""
	}
	return strings.TrimSpace(lines[lineIdx])
}

func collectASTFieldRefs(fset *token.FileSet, file *ast.File, out map[string]fieldRefs) {
	if file == nil {
		return
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		varTypes := make(map[string]string)
		recordFieldList := func(fl *ast.FieldList) {
			if fl == nil {
				return
			}
			for _, f := range fl.List {
				tname := baseTypeName(f.Type)
				if tname == "" {
					continue
				}
				for _, name := range f.Names {
					varTypes[name.Name] = tname
				}
			}
		}
		recordFieldList(fn.Recv)
		recordFieldList(fn.Type.Params)

		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch stmt := n.(type) {
			case *ast.AssignStmt:
				for i, lhs := range stmt.Lhs {
					if i >= len(stmt.Rhs) {
						continue
					}
					if id, ok := lhs.(*ast.Ident); ok && stmt.Tok == token.DEFINE {
						if tname := inferExprStruct(stmt.Rhs[i]); tname != "" {
							varTypes[id.Name] = tname
						}
					}
					if sel, ok := lhs.(*ast.SelectorExpr); ok {
						if id, ok := sel.X.(*ast.Ident); ok {
							if sname := varTypes[id.Name]; sname != "" {
								key := sname + "." + sel.Sel.Name
								rhs := compactExpr(fset, stmt.Rhs[i])
								if rhs != "" {
									fr := out[key]
									fr.written = addUniqueCompact(fr.written, rhs, 2)
									out[key] = fr
								}
							}
						}
					}
				}
			case *ast.CompositeLit:
				sname := baseTypeName(stmt.Type)
				if sname == "" {
					return true
				}
				for _, elt := range stmt.Elts {
					kv, ok := elt.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					fk, ok := kv.Key.(*ast.Ident)
					if !ok {
						continue
					}
					rhs := compactExpr(fset, kv.Value)
					if rhs != "" {
						key := sname + "." + fk.Name
						fr := out[key]
						fr.written = addUniqueCompact(fr.written, rhs, 2)
						out[key] = fr
					}
				}
			case *ast.CallExpr:
				callee := compactExpr(fset, stmt.Fun)
				if callee == "" {
					return true
				}
				for _, arg := range stmt.Args {
					if sel, ok := arg.(*ast.SelectorExpr); ok {
						if id, ok := sel.X.(*ast.Ident); ok {
							if sname := varTypes[id.Name]; sname != "" {
								key := sname + "." + sel.Sel.Name
								fr := out[key]
								fr.used = addUniqueCompact(fr.used, callee, 2)
								out[key] = fr
							}
						}
					}
				}
			}
			return true
		})
	}
}

func baseTypeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return baseTypeName(t.X)
	case *ast.SelectorExpr:
		return t.Sel.Name
	default:
		return ""
	}
}

func inferExprStruct(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.CompositeLit:
		return baseTypeName(e.Type)
	case *ast.UnaryExpr:
		if e.Op == token.AND {
			return inferExprStruct(e.X)
		}
	}
	return ""
}

func compactExpr(fset *token.FileSet, expr ast.Expr) string {
	if expr == nil || fset == nil {
		return ""
	}
	var buf bytes.Buffer
	if err := printer.Fprint(&buf, fset, expr); err != nil {
		return ""
	}
	s := strings.Join(strings.Fields(buf.String()), " ")
	if len(s) > 40 {
		s = s[:40]
	}
	return s
}

func classifyRefLine(line, fieldName string) (written, used string) {
	needle := "." + fieldName
	idx := strings.Index(line, needle)
	if idx < 0 {
		return "", ""
	}
	// Assignment write: x.Field = rhs
	if eqIdx := strings.Index(line, " = "); eqIdx > idx {
		rhs := strings.TrimSpace(line[eqIdx+3:])
		if len(rhs) > 40 {
			rhs = rhs[:40]
		}
		return rhs, ""
	}
	// Struct literal write: Field: rhs
	if strings.HasPrefix(line, fieldName+":") {
		rhs := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, fieldName+":"), ","))
		if len(rhs) > 40 {
			rhs = rhs[:40]
		}
		return rhs, ""
	}
	// Call usage: fn(..., x.Field, ...)
	if pIdx := strings.IndexByte(line, '('); pIdx > 0 && pIdx < idx {
		fn := strings.TrimSpace(line[:pIdx])
		if sp := strings.LastIndexAny(fn, " \t=:"); sp >= 0 {
			fn = fn[sp+1:]
		}
		if len(fn) > 0 && len(fn) <= 40 {
			return "", fn
		}
	}
	return "", ""
}

func addUniqueCompact(list []string, item string, max int) []string {
	if item == "" || len(list) >= max {
		return list
	}
	for _, existing := range list {
		if existing == item {
			return list
		}
	}
	return append(list, item)
}

func compactJoin(items []string, maxChars int) string {
	if len(items) == 0 {
		return ""
	}
	joined := strings.Join(items, ", ")
	if len(joined) > maxChars {
		joined = joined[:maxChars]
	}
	return joined
}

// cleanStructTag keeps only high-signal semantic struct tag entries compactly.
func cleanStructTag(tagLit *ast.BasicLit) string {
	if tagLit == nil {
		return ""
	}
	raw, err := strconv.Unquote(tagLit.Value)
	if err != nil || strings.TrimSpace(raw) == "" {
		return ""
	}
	st := reflect.StructTag(raw)
	var parts []string
	for _, key := range []string{"json", "db", "yaml", "validate", "gorm", "sql"} {
		val := strings.TrimSpace(st.Get(key))
		if val == "" || val == "-" {
			continue
		}
		// Strip trailing options like ",omitempty" for json/yaml.
		if key == "json" || key == "yaml" {
			if name, _, ok := strings.Cut(val, ","); ok {
				val = strings.TrimSpace(name)
			}
			if val == "" || val == "-" {
				continue
			}
		}
		parts = append(parts, fmt.Sprintf(`%s=%q`, key, val))
	}
	return strings.Join(parts, " ")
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

func (c *goplsClient) References(ctx context.Context, uri string, line, character int) ([]lspLocation, error) {
	raw, err := c.call(ctx, "textDocument/references", map[string]any{
		"textDocument": map[string]any{"uri": uri},
		"position":     map[string]any{"line": line, "character": character},
		"context":      map[string]any{"includeDeclaration": false},
	})
	if err != nil || len(raw) == 0 || string(raw) == "null" {
		return nil, err
	}
	var locs []lspLocation
	if err := json.Unmarshal(raw, &locs); err != nil {
		return nil, err
	}
	return locs, nil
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
