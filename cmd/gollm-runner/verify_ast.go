package main

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"strings"
)

// verifyWantSubsAST checks whether outputCode semantically satisfies every
// expected assertion in wantSubs. Exact substring matches short-circuit
// immediately; any remaining assertions are verified against the parsed Go AST
// so that gofmt alignment, different range loop variable names, append-based
// slice construction, or field-by-field struct initialization are accepted
// while genuinely wrong field mappings are still rejected.
func verifyWantSubsAST(outputCode string, wantSubs []string) bool {
	if len(wantSubs) == 0 {
		return true
	}
	var remaining []string
	for _, sub := range wantSubs {
		if !strings.Contains(outputCode, sub) {
			remaining = append(remaining, sub)
		}
	}
	if len(remaining) == 0 {
		return true
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "out.go", outputCode, 0)
	if err != nil {
		return false
	}

	idx := buildASTIndex(fset, file)
	for _, sub := range remaining {
		if !idx.matches(sub) {
			return false
		}
	}
	return true
}

type astIndex struct {
	// fieldAssigns maps destination field name -> set of normalized RHS expressions
	// collected from both struct literals (Key: val) and field assignments (x.Key = val).
	fieldAssigns map[string]map[string]bool
	// mapAssigns maps normalized index expression -> set of normalized RHS expressions
	// collected from m[k] = v assignments.
	mapAssigns map[string]map[string]bool
	// sliceTypes holds normalized slice type strings allocated or declared (e.g. "[]CommitID").
	sliceTypes map[string]bool
	// mapTypes holds normalized map type strings allocated or declared (e.g. "map[int64]*User").
	mapTypes map[string]bool
	// exprs holds every normalized expression in the file (loop vars normalized to "$ITEM").
	exprs map[string]bool
}

func buildASTIndex(fset *token.FileSet, file *ast.File) *astIndex {
	idx := &astIndex{
		fieldAssigns: make(map[string]map[string]bool),
		mapAssigns:   make(map[string]map[string]bool),
		sliceTypes:   make(map[string]bool),
		mapTypes:     make(map[string]bool),
		exprs:        make(map[string]bool),
	}

	// Track active range loop variables and indexed slice expressions per scope.
	var walk func(node ast.Node, loopVars map[string]bool, indexExprs map[string]bool)
	walk = func(node ast.Node, loopVars map[string]bool, indexExprs map[string]bool) {
		if node == nil {
			return
		}
		switch n := node.(type) {
		case *ast.RangeStmt:
			childVars := cloneSet(loopVars)
			childIdx := cloneSet(indexExprs)
			if id, ok := n.Value.(*ast.Ident); ok && id.Name != "_" {
				childVars[id.Name] = true
			}
			if keyID, ok := n.Key.(*ast.Ident); ok && keyID.Name != "_" {
				xStr := formatNode(fset, n.X)
				if xStr != "" {
					childIdx[xStr+"["+keyID.Name+"]"] = true
				}
			}
			walk(n.X, loopVars, indexExprs)
			walk(n.Body, childVars, childIdx)
			return

		case *ast.ForStmt:
			childVars := cloneSet(loopVars)
			childIdx := cloneSet(indexExprs)
			// Detect classic `for i := 0; i < len(xs); i++` indexed loops.
			if assign, ok := n.Init.(*ast.AssignStmt); ok && len(assign.Lhs) == 1 {
				if idxID, ok := assign.Lhs[0].(*ast.Ident); ok {
					if bin, ok := n.Cond.(*ast.BinaryExpr); ok {
						if call, ok := bin.Y.(*ast.CallExpr); ok {
							if fn, ok := call.Fun.(*ast.Ident); ok && fn.Name == "len" && len(call.Args) == 1 {
								xStr := formatNode(fset, call.Args[0])
								if xStr != "" {
									childIdx[xStr+"["+idxID.Name+"]"] = true
								}
							}
						}
					}
				}
			}
			walk(n.Init, loopVars, indexExprs)
			walk(n.Cond, childVars, childIdx)
			walk(n.Post, childVars, childIdx)
			walk(n.Body, childVars, childIdx)
			return

		case *ast.KeyValueExpr:
			if keyID, ok := n.Key.(*ast.Ident); ok {
				valNorm := normalizeExpr(fset, n.Value, loopVars, indexExprs)
				addNested(idx.fieldAssigns, keyID.Name, valNorm)
				// Also record raw (non-loop-normalized) form so non-loop params match cleanly.
				valRaw := compactSpaces(formatNode(fset, n.Value))
				addNested(idx.fieldAssigns, keyID.Name, valRaw)
			}

		case *ast.AssignStmt:
			if len(n.Lhs) == len(n.Rhs) {
				for i := range n.Lhs {
					switch lhs := n.Lhs[i].(type) {
					case *ast.SelectorExpr:
						valNorm := normalizeExpr(fset, n.Rhs[i], loopVars, indexExprs)
						addNested(idx.fieldAssigns, lhs.Sel.Name, valNorm)
						addNested(idx.fieldAssigns, lhs.Sel.Name, compactSpaces(formatNode(fset, n.Rhs[i])))
					case *ast.IndexExpr:
						kNorm := normalizeExpr(fset, lhs.Index, loopVars, indexExprs)
						vNorm := normalizeExpr(fset, n.Rhs[i], loopVars, indexExprs)
						addNested(idx.mapAssigns, kNorm, vNorm)
						addNested(idx.mapAssigns, compactSpaces(formatNode(fset, lhs.Index)), compactSpaces(formatNode(fset, n.Rhs[i])))
					}
				}
			}

		case *ast.CallExpr:
			if fn, ok := n.Fun.(*ast.Ident); ok && fn.Name == "make" && len(n.Args) >= 1 {
				tStr := compactSpaces(formatNode(fset, n.Args[0]))
				if strings.HasPrefix(tStr, "[]") {
					idx.sliceTypes[tStr] = true
				} else if strings.HasPrefix(tStr, "map[") {
					idx.mapTypes[tStr] = true
				}
			}

		case *ast.CompositeLit:
			if n.Type != nil {
				tStr := compactSpaces(formatNode(fset, n.Type))
				if strings.HasPrefix(tStr, "[]") {
					idx.sliceTypes[tStr] = true
				} else if strings.HasPrefix(tStr, "map[") {
					idx.mapTypes[tStr] = true
				}
			}

		case *ast.ValueSpec:
			if n.Type != nil {
				tStr := compactSpaces(formatNode(fset, n.Type))
				if strings.HasPrefix(tStr, "[]") {
					idx.sliceTypes[tStr] = true
				} else if strings.HasPrefix(tStr, "map[") {
					idx.mapTypes[tStr] = true
				}
			}
		}

		if expr, ok := node.(ast.Expr); ok {
			idx.exprs[normalizeExpr(fset, expr, loopVars, indexExprs)] = true
			idx.exprs[compactSpaces(formatNode(fset, expr))] = true
		}

		ast.Inspect(node, func(child ast.Node) bool {
			if child == nil || child == node {
				return true
			}
			// Delegate nested loops & direct children recursively so scope stays accurate.
			switch child.(type) {
			case *ast.RangeStmt, *ast.ForStmt:
				walk(child, loopVars, indexExprs)
				return false
			default:
				walk(child, loopVars, indexExprs)
				return false
			}
		})
	}

	walk(file, nil, nil)
	return idx
}

func (idx *astIndex) matches(want string) bool {
	w := strings.TrimSpace(want)
	if w == "" {
		return true
	}

	// 1. Slice or map allocation: `make([]T, ...)` or `make(map[K]V, ...)`
	if strings.HasPrefix(w, "make(") && strings.HasSuffix(w, ")") {
		inner := strings.TrimSpace(w[len("make(") : len(w)-1])
		typeArg := firstTopLevelArg(inner)
		typeArg = compactSpaces(typeArg)
		if strings.HasPrefix(typeArg, "[]") {
			return idx.sliceTypes[typeArg]
		}
		if strings.HasPrefix(typeArg, "map[") {
			return idx.mapTypes[typeArg]
		}
	}

	// 2. Map assignment: `[keyExpr] = valExpr` (including truncated composite-literal prefixes like `[item.Email] = APIEmail{`)
	if strings.HasPrefix(w, "[") {
		if eq := strings.Index(w, "] ="); eq > 1 {
			wantKey := normalizeWantExpr(strings.TrimSpace(w[1:eq]))
			wantValRaw := strings.TrimSpace(w[eq+3:])
			wantVal := normalizeWantExpr(wantValRaw)
			if vals, ok := idx.mapAssigns[wantKey]; ok {
				if wantVal == "" || vals[wantVal] {
					return true
				}
				if strings.HasSuffix(wantValRaw, "{") {
					prefix := compactSpaces(wantValRaw)
					for got := range vals {
						if strings.HasPrefix(got, prefix) {
							return true
						}
					}
				}
			}
			return false
		}
	}

	// 3. Struct field assignment: `Field: expr`
	if colon := strings.Index(w, ":"); colon > 0 && !strings.Contains(w[:colon], " ") && !strings.Contains(w[:colon], "(") && !strings.Contains(w[:colon], "[") {
		fieldName := strings.TrimSpace(w[:colon])
		wantValRaw := strings.TrimSpace(w[colon+1:])
		wantValNorm := normalizeWantExpr(wantValRaw)
		if vals, ok := idx.fieldAssigns[fieldName]; ok {
			if vals[wantValNorm] || vals[compactSpaces(wantValRaw)] {
				return true
			}
			// Handle deref/address-of or selector suffix equivalence when wantVal is a prefix or sub-expr.
			for got := range vals {
				if got == wantValNorm {
					return true
				}
			}
		}
		return false
	}

	// 4. General expression (e.g. `c.Tree.SHA`, `*item.SHA`, `item.ID`)
	wNorm := normalizeWantExpr(w)
	if idx.exprs[wNorm] || idx.exprs[compactSpaces(w)] {
		return true
	}
	return false
}

func normalizeWantExpr(exprStr string) string {
	expr, err := parser.ParseExpr(exprStr)
	if err != nil {
		return compactSpaces(exprStr)
	}
	fset := token.NewFileSet()
	return normalizeExpr(fset, expr, map[string]bool{"item": true}, nil)
}

func normalizeExpr(fset *token.FileSet, expr ast.Expr, loopVars map[string]bool, indexExprs map[string]bool) string {
	if expr == nil {
		return ""
	}
	raw := compactSpaces(formatNode(fset, expr))
	if indexExprs != nil && indexExprs[raw] {
		return "$ITEM"
	}
	switch e := expr.(type) {
	case *ast.Ident:
		if loopVars != nil && loopVars[e.Name] {
			return "$ITEM"
		}
		return e.Name
	case *ast.SelectorExpr:
		return normalizeExpr(fset, e.X, loopVars, indexExprs) + "." + e.Sel.Name
	case *ast.StarExpr:
		return "*" + normalizeExpr(fset, e.X, loopVars, indexExprs)
	case *ast.UnaryExpr:
		return e.Op.String() + normalizeExpr(fset, e.X, loopVars, indexExprs)
	case *ast.ParenExpr:
		return normalizeExpr(fset, e.X, loopVars, indexExprs)
	case *ast.BinaryExpr:
		return normalizeExpr(fset, e.X, loopVars, indexExprs) + " " + e.Op.String() + " " + normalizeExpr(fset, e.Y, loopVars, indexExprs)
	case *ast.IndexExpr:
		return normalizeExpr(fset, e.X, loopVars, indexExprs) + "[" + normalizeExpr(fset, e.Index, loopVars, indexExprs) + "]"
	case *ast.CallExpr:
		args := make([]string, len(e.Args))
		for i, a := range e.Args {
			args[i] = normalizeExpr(fset, a, loopVars, indexExprs)
		}
		return normalizeExpr(fset, e.Fun, loopVars, indexExprs) + "(" + strings.Join(args, ", ") + ")"
	default:
		return raw
	}
}

func formatNode(fset *token.FileSet, node ast.Node) string {
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, node); err != nil {
		return ""
	}
	return buf.String()
}

func compactSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func firstTopLevelArg(s string) string {
	depth := 0
	for i, r := range s {
		switch r {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case ',':
			if depth == 0 {
				return s[:i]
			}
		}
	}
	return s
}

func cloneSet(m map[string]bool) map[string]bool {
	out := make(map[string]bool, len(m)+2)
	for k, v := range m {
		out[k] = v
	}
	return out
}

func addNested(m map[string]map[string]bool, k, v string) {
	if v == "" {
		return
	}
	if m[k] == nil {
		m[k] = make(map[string]bool)
	}
	m[k][v] = true
}
