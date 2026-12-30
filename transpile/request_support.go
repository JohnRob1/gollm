package transpile

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"gollm/decision"
)

var routeParamRegexp = regexp.MustCompile(`\{([a-zA-Z0-9_]+)\}`)

type reqFieldSource struct {
	kind      string // "path", "query", "header", "json_body"
	paramName string // path param, query key, or header name
}

func (e *emitter) rewriteDecideRequestStmt(stmt ast.Stmt, hoisted *[]ast.Stmt) (ast.Stmt, bool, error) {
	switch s := stmt.(type) {
	case *ast.ReturnStmt:
		if len(s.Results) == 1 {
			if call, ok := s.Results[0].(*ast.CallExpr); ok {
				if method, matched := matchDecideCall(call, e.decideAlias); matched && method == "Request" {
					out, err := e.lowerDecideRequest(call, nil, token.ILLEGAL, hoisted)
					return out, true, err
				}
			}
		}
	case *ast.AssignStmt:
		if len(s.Lhs) == 2 && len(s.Rhs) == 1 {
			if call, ok := s.Rhs[0].(*ast.CallExpr); ok {
				if method, matched := matchDecideCall(call, e.decideAlias); matched && method == "Request" {
					out, err := e.lowerDecideRequest(call, s.Lhs, s.Tok, hoisted)
					return out, true, err
				}
			}
		}
	}
	return stmt, false, nil
}

func (e *emitter) lowerDecideRequest(call *ast.CallExpr, assignLhs []ast.Expr, assignTok token.Token, hoisted *[]ast.Stmt) (ast.Stmt, error) {
	pos := e.fset.Position(call.Pos())
	loc := fmt.Sprintf("%s:%d:%d", e.filename, pos.Line, pos.Column)

	if len(call.Args) < 2 || len(call.Args) > 3 {
		return nil, fmt.Errorf("%s: gollm: decide.Request expects (r *http.Request, route string, [Req{...}])", loc)
	}

	// Determine (Req, error) return tuple.
	tup, ok := e.info.TypeOf(call).(*types.Tuple)
	if !ok || tup.Len() != 2 {
		return nil, fmt.Errorf("%s: gollm: decide.Request: could not determine (Req, error) return type", loc)
	}
	dstType := tup.At(0).Type()
	dstStruct, ok := dstType.Underlying().(*types.Struct)
	if !ok {
		return nil, fmt.Errorf("%s: gollm: decide.Request: destination type %s must be a struct", loc, e.res.ts(dstType))
	}

	// Validate arg 0 is *http.Request.
	reqArgType := e.info.TypeOf(call.Args[0])
	if !isHTTPRequestPtr(reqArgType) {
		return nil, fmt.Errorf("%s: gollm: decide.Request: first argument must be *http.Request (got %s)", loc, e.res.ts(reqArgType))
	}

	// Validate arg 1 is a string literal route pattern.
	routeLit, ok := call.Args[1].(*ast.BasicLit)
	if !ok || routeLit.Kind != token.STRING {
		return nil, fmt.Errorf("%s: gollm: decide.Request: second argument (route) must be a string literal", loc)
	}
	route, err := strconv.Unquote(routeLit.Value)
	if err != nil {
		return nil, fmt.Errorf("%s: gollm: decide.Request: invalid route string literal: %w", loc, err)
	}

	// Optional arg 2: Req{...} explicit overrides.
	overridden := make(map[string]bool)
	var overrideElts []*ast.KeyValueExpr
	if len(call.Args) == 3 {
		lit, ok := call.Args[2].(*ast.CompositeLit)
		if !ok {
			return nil, fmt.Errorf("%s: gollm: decide.Request: third argument must be a %s{...} override literal", loc, e.res.ts(dstType))
		}
		if litType := e.info.TypeOf(lit); litType != nil && !types.AssignableTo(litType, dstType) {
			return nil, fmt.Errorf("%s: gollm: decide.Request: override literal must be assignable to %s (got %s)", loc, e.res.ts(dstType), e.res.ts(litType))
		}
		for _, elt := range lit.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			key, ok := kv.Key.(*ast.Ident)
			if !ok {
				continue
			}
			overridden[key.Name] = true
			overrideElts = append(overrideElts, kv)
		}
	}

	httpMethod, routeParams := parseRoutePattern(route)
	hasJSONBodyMethod := httpMethod == "POST" || httpMethod == "PUT" || httpMethod == "PATCH" || httpMethod == ""

	dstName := shortTypeName(e.res.ts(dstType))
	if idx := strings.LastIndexByte(dstName, '.'); idx >= 0 {
		dstName = dstName[idx+1:]
	}

	// Determine source binding for each exported non-overridden field.
	type boundField struct {
		field *types.Var
		src   reqFieldSource
	}
	var fields []boundField
	claimedPath := make(map[string]bool)
	usedJSON := false

	// Pass A: deterministic bindings (explicit tags and exact {param} matches).
	var pending []*types.Var
	for i := range dstStruct.NumFields() {
		f := dstStruct.Field(i)
		if !f.Exported() || overridden[f.Name()] {
			continue
		}
		rawTag := dstStruct.Tag(i)
		st := reflect.StructTag(rawTag)

		if v := cleanTagName(st.Get("path")); v != "" {
			claimedPath[v] = true
			fields = append(fields, boundField{field: f, src: reqFieldSource{kind: "path", paramName: v}})
			continue
		}
		if v := cleanTagName(st.Get("query")); v != "" {
			fields = append(fields, boundField{field: f, src: reqFieldSource{kind: "query", paramName: v}})
			continue
		}
		if v := cleanTagName(st.Get("header")); v != "" {
			fields = append(fields, boundField{field: f, src: reqFieldSource{kind: "header", paramName: v}})
			continue
		}
		if param, ok := exactRouteParamMatch(f.Name(), routeParams, claimedPath); ok {
			claimedPath[param] = true
			fields = append(fields, boundField{field: f, src: reqFieldSource{kind: "path", paramName: param}})
			continue
		}
		if hasJSONBodyMethod {
			if v := cleanTagName(st.Get("json")); v != "" {
				usedJSON = true
				fields = append(fields, boundField{field: f, src: reqFieldSource{kind: "json_body"}})
				continue
			}
		}
		pending = append(pending, f)
	}

	// Pass B: COBA resolution for remaining fields (requires evidence!).
	for _, f := range pending {
		doc := ""
		tagStr := ""
		if e.res.codeCtx != nil {
			doc = e.res.codeCtx.FieldDoc(e.ctx, dstName, f.Name())
			tagStr = e.res.codeCtx.FieldTag(dstName, f.Name())
		}
		if doc == "" && tagStr == "" {
			return nil, fmt.Errorf(
				"%s: gollm: no evidence for request field %s.%s (%s) on route %q\n  gollm does not bind HTTP request fields by name alone without path/query/header/json tags or doc comments\n  fix: add a path/query/header/json tag, doc comment, or explicit %s{...} override",
				loc, dstName, f.Name(), e.res.ts(f.Type()), route, dstName,
			)
		}

		// Build source candidates.
		var opts []decision.Option
		for _, p := range routeParams {
			if claimedPath[p] {
				continue
			}
			opts = append(opts, decision.Option{
				Label:       "path:" + p,
				Description: fmt.Sprintf("HTTP URL path parameter {%s} from route %q", p, route),
			})
		}
		opts = append(opts,
			decision.Option{
				Label:       "query",
				Description: fmt.Sprintf("HTTP URL query string parameter (r.URL.Query().Get(%q))", camelToSnake(f.Name())),
			},
			decision.Option{
				Label:       "header",
				Description: fmt.Sprintf("HTTP request header (r.Header.Get(%q))", camelToHeader(f.Name())),
			},
		)
		if hasJSONBodyMethod {
			opts = append(opts, decision.Option{
				Label:       "json_body",
				Description: "HTTP JSON request body field decoded with json.NewDecoder(r.Body)",
			})
		}

		chosen, err := e.resolveRequestSource(loc, dstName, f, route, tagStr, doc, opts)
		if err != nil {
			return nil, err
		}
		switch {
		case strings.HasPrefix(chosen, "path:"):
			p := strings.TrimPrefix(chosen, "path:")
			claimedPath[p] = true
			fields = append(fields, boundField{field: f, src: reqFieldSource{kind: "path", paramName: p}})
		case chosen == "query":
			fields = append(fields, boundField{field: f, src: reqFieldSource{kind: "query", paramName: camelToSnake(f.Name())}})
		case chosen == "header":
			fields = append(fields, boundField{field: f, src: reqFieldSource{kind: "header", paramName: camelToHeader(f.Name())}})
		case chosen == "json_body":
			usedJSON = true
			fields = append(fields, boundField{field: f, src: reqFieldSource{kind: "json_body"}})
		default:
			return nil, fmt.Errorf("%s: gollm: unexpected HTTP source %q for %s.%s", loc, chosen, dstName, f.Name())
		}
	}

	// Emit clean zero-reflection stdlib Go.
	e.tmpSeq++
	id := e.tmpSeq
	reqVar := fmt.Sprintf("_req%d", id)
	errVar := fmt.Sprintf("_reqErr%d", id)
	reqExpr := cloneExpr(call.Args[0])

	// Check which stdlib imports are needed.
	needStrconv := false
	needFmt := false
	needJSON := usedJSON
	for _, bf := range fields {
		if bf.src.kind != "json_body" && !isStringBasic(bf.field.Type()) {
			needStrconv = true
			needFmt = true
		}
	}
	if needJSON {
		needFmt = true
		ensureImport(e.file, "encoding/json")
	}
	if needStrconv {
		ensureImport(e.file, "strconv")
	}
	if needFmt {
		ensureImport(e.file, "fmt")
	}

	// Declare var _reqN Req and var _reqErrN error (when assigning).
	*hoisted = append(*hoisted, &ast.DeclStmt{
		Decl: &ast.GenDecl{
			Tok: token.VAR,
			Specs: []ast.Spec{
				&ast.ValueSpec{
					Names: []*ast.Ident{ast.NewIdent(reqVar)},
					Type:  mustParseExpr(e.res.ts(dstType)),
				},
			},
		},
	})

	isAssign := assignLhs != nil
	if isAssign {
		*hoisted = append(*hoisted, &ast.DeclStmt{
			Decl: &ast.GenDecl{
				Tok: token.VAR,
				Specs: []ast.Spec{
					&ast.ValueSpec{
						Names: []*ast.Ident{ast.NewIdent(errVar)},
						Type:  ast.NewIdent("error"),
					},
				},
			},
		})
	}

	emitErr := func(errCall ast.Expr) ast.Stmt {
		if isAssign {
			return &ast.AssignStmt{
				Lhs: []ast.Expr{ast.NewIdent(errVar)},
				Tok: token.ASSIGN,
				Rhs: []ast.Expr{errCall},
			}
		}
		return &ast.ReturnStmt{
			Results: []ast.Expr{zeroValueExpr(dstType), errCall},
		}
	}

	// Optional JSON body decode first so path/query/header take precedence.
	if usedJSON {
		decErr := ast.NewIdent("_err")
		decCall := &ast.CallExpr{
			Fun: &ast.SelectorExpr{
				X: &ast.CallExpr{
					Fun:  &ast.SelectorExpr{X: ast.NewIdent("json"), Sel: ast.NewIdent("NewDecoder")},
					Args: []ast.Expr{&ast.SelectorExpr{X: cloneExpr(reqExpr), Sel: ast.NewIdent("Body")}},
				},
				Sel: ast.NewIdent("Decode"),
			},
			Args: []ast.Expr{&ast.UnaryExpr{Op: token.AND, X: ast.NewIdent(reqVar)}},
		}
		wrap := fmtErrorfCall(fmt.Sprintf("decode %s body: %%w", dstName), decErr)
		*hoisted = append(*hoisted, &ast.IfStmt{
			Init: &ast.AssignStmt{Lhs: []ast.Expr{decErr}, Tok: token.DEFINE, Rhs: []ast.Expr{decCall}},
			Cond: &ast.BinaryExpr{X: decErr, Op: token.NEQ, Y: ast.NewIdent("nil")},
			Body: &ast.BlockStmt{List: []ast.Stmt{emitErr(wrap)}},
		})
	}

	// Emit path, query, and header extractions.
	for i, bf := range fields {
		if bf.src.kind == "json_body" {
			continue
		}
		var rawExpr ast.Expr
		switch bf.src.kind {
		case "path":
			rawExpr = &ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: cloneExpr(reqExpr), Sel: ast.NewIdent("PathValue")},
				Args: []ast.Expr{&ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(bf.src.paramName)}},
			}
		case "query":
			rawExpr = &ast.CallExpr{
				Fun: &ast.SelectorExpr{
					X: &ast.CallExpr{
						Fun: &ast.SelectorExpr{
							X:   &ast.SelectorExpr{X: cloneExpr(reqExpr), Sel: ast.NewIdent("URL")},
							Sel: ast.NewIdent("Query"),
						},
					},
					Sel: ast.NewIdent("Get"),
				},
				Args: []ast.Expr{&ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(bf.src.paramName)}},
			}
		case "header":
			rawExpr = &ast.CallExpr{
				Fun: &ast.SelectorExpr{
					X:   &ast.SelectorExpr{X: cloneExpr(reqExpr), Sel: ast.NewIdent("Header")},
					Sel: ast.NewIdent("Get"),
				},
				Args: []ast.Expr{&ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(bf.src.paramName)}},
			}
		}

		dstField := &ast.SelectorExpr{X: ast.NewIdent(reqVar), Sel: ast.NewIdent(bf.field.Name())}
		if isStringBasic(bf.field.Type()) {
			assign := &ast.AssignStmt{Lhs: []ast.Expr{dstField}, Tok: token.ASSIGN, Rhs: []ast.Expr{rawExpr}}
			if isAssign {
				*hoisted = append(*hoisted, &ast.IfStmt{
					Cond: &ast.BinaryExpr{X: ast.NewIdent(errVar), Op: token.EQL, Y: ast.NewIdent("nil")},
					Body: &ast.BlockStmt{List: []ast.Stmt{assign}},
				})
			} else {
				*hoisted = append(*hoisted, assign)
			}
			continue
		}

		// Non-string scalar parsing via strconv.
		rawVar := fmt.Sprintf("_rv%d_%d", id, i)
		parseStmts, err := buildStrconvStmts(rawVar, dstField, bf.field.Type(), bf.src.paramName, emitErr)
		if err != nil {
			return nil, fmt.Errorf("%s: gollm: decide.Request: %s.%s: %w", loc, dstName, bf.field.Name(), err)
		}
		cond := &ast.BinaryExpr{X: ast.NewIdent(rawVar), Op: token.NEQ, Y: &ast.BasicLit{Kind: token.STRING, Value: `""`}}
		if isAssign {
			cond = &ast.BinaryExpr{
				X:  &ast.BinaryExpr{X: ast.NewIdent(errVar), Op: token.EQL, Y: ast.NewIdent("nil")},
				Op: token.LAND,
				Y:  cond,
			}
		}
		*hoisted = append(*hoisted, &ast.IfStmt{
			Init: &ast.AssignStmt{Lhs: []ast.Expr{ast.NewIdent(rawVar)}, Tok: token.DEFINE, Rhs: []ast.Expr{rawExpr}},
			Cond: cond,
			Body: &ast.BlockStmt{List: parseStmts},
		})
	}

	// Apply explicit Req{...} overrides unconditionally (or when err == nil for assignment form).
	for _, kv := range overrideElts {
		key := kv.Key.(*ast.Ident)
		assign := &ast.AssignStmt{
			Lhs: []ast.Expr{&ast.SelectorExpr{X: ast.NewIdent(reqVar), Sel: ast.NewIdent(key.Name)}},
			Tok: token.ASSIGN,
			Rhs: []ast.Expr{stripExprPos(kv.Value)},
		}
		if isAssign {
			*hoisted = append(*hoisted, &ast.IfStmt{
				Cond: &ast.BinaryExpr{X: ast.NewIdent(errVar), Op: token.EQL, Y: ast.NewIdent("nil")},
				Body: &ast.BlockStmt{List: []ast.Stmt{assign}},
			})
		} else {
			*hoisted = append(*hoisted, assign)
		}
	}

	if isAssign {
		return &ast.AssignStmt{
			Lhs: assignLhs,
			Tok: assignTok,
			Rhs: []ast.Expr{ast.NewIdent(reqVar), ast.NewIdent(errVar)},
		}, nil
	}
	return &ast.ReturnStmt{
		Results: []ast.Expr{ast.NewIdent(reqVar), ast.NewIdent("nil")},
	}, nil
}

func (e *emitter) resolveRequestSource(loc, dstName string, f *types.Var, route, tagStr, doc string, fwdOpts []decision.Option) (string, error) {
	if e.res == nil || e.res.decider == nil {
		return "", fmt.Errorf("%s: gollm: no decider configured for %s.%s", loc, dstName, f.Name())
	}
	tag := "none"
	if tagStr != "" {
		tag = tagStr
	}
	docVal := "none"
	if doc != "" {
		docVal = doc
	}
	ev := []string{"tag: " + tag, "doc: " + docVal}
	state := fmt.Sprintf("Binding HTTP request %q into %s.%s (%s). Evidence: %s.",
		route, dstName, f.Name(), e.res.ts(f.Type()), strings.Join(ev, " | "))
	instr := fmt.Sprintf("Which HTTP request source provides %s (%s)?", humanizeTarget(f.Name()), e.res.ts(f.Type()))

	revOpts := slices.Clone(fwdOpts)
	slices.Reverse(revOpts)

	tCall := time.Now()
	rF, err := e.res.decider.Choice(e.ctx, state, instr, fwdOpts...)
	if err != nil {
		return "", fmt.Errorf("%s: gollm: model call failed for %s.%s: %w", loc, dstName, f.Name(), err)
	}
	rR, err := e.res.decider.Choice(e.ctx, state, instr, revOpts...)
	if err != nil {
		return "", fmt.Errorf("%s: gollm: reverse model call failed for %s.%s: %w", loc, dstName, f.Name(), err)
	}
	ms := float64(time.Since(tCall).Microseconds()) / 1000.0
	fm, rm := top2Margin(rF), top2Margin(rR)
	avgConf := (rF.Confidence + rR.Confidence) / 2
	avgMargin := (fm + rm) / 2

	passed := rF.Selected == rR.Selected && avgConf >= e.res.minConfidence && avgMargin >= e.res.minMargin
	method := "model"
	sel := rF.Selected
	if !passed {
		method = "rejected"
		sel = ""
	}
	e.res.traces = append(e.res.traces, Trace{
		Location: loc, Dest: dstName + "." + f.Name(), SrcType: "*http.Request",
		Selected: sel, Method: method, Model: e.res.modelName, DurationMs: ms,
		State: state, Instructions: instr, Options: fwdOpts,
		FwdSelected: rF.Selected, RevSelected: rR.Selected,
		FwdConf: rF.Confidence, RevConf: rR.Confidence,
		FwdMargin: fm, RevMargin: rm,
		FwdProbs: rF.Probabilities, RevProbs: rR.Probabilities,
	})
	if !passed {
		return "", fmt.Errorf(
			"%s: gollm: ambiguous HTTP binding for %s.%s (%s) on route %q\n  forward: %s (conf=%.2f, margin=%.2f), reverse: %s (conf=%.2f, margin=%.2f), floors=(conf=%.2f, margin=%.2f)\n  fix: add a path/query/header/json tag, doc comment, or explicit %s{...} override",
			loc, dstName, f.Name(), e.res.ts(f.Type()), route,
			rF.Selected, rF.Confidence, fm, rR.Selected, rR.Confidence, rm,
			e.res.minConfidence, e.res.minMargin, dstName,
		)
	}
	return rF.Selected, nil
}

func isHTTPRequestPtr(t types.Type) bool {
	if t == nil {
		return false
	}
	ptr, ok := t.(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := ptr.Elem().(*types.Named)
	if !ok || named.Obj() == nil || named.Obj().Pkg() == nil {
		return false
	}
	return named.Obj().Pkg().Path() == "net/http" && named.Obj().Name() == "Request"
}

func isStringBasic(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Info()&types.IsString != 0
}

func parseRoutePattern(route string) (method string, params []string) {
	trimmed := strings.TrimSpace(route)
	if sp := strings.IndexByte(trimmed, ' '); sp > 0 {
		m := strings.ToUpper(strings.TrimSpace(trimmed[:sp]))
		switch m {
		case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS":
			method = m
			trimmed = strings.TrimSpace(trimmed[sp+1:])
		}
	}
	for _, m := range routeParamRegexp.FindAllStringSubmatch(trimmed, -1) {
		params = append(params, m[1])
	}
	return method, params
}

func exactRouteParamMatch(fieldName string, params []string, claimed map[string]bool) (string, bool) {
	nf := normalizeIdent(fieldName)
	for _, p := range params {
		if claimed[p] {
			continue
		}
		if normalizeIdent(p) == nf {
			return p, true
		}
	}
	return "", false
}

func normalizeIdent(s string) string {
	return strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(s, "_", ""), "-", ""))
}

func cleanTagName(val string) string {
	val = strings.TrimSpace(val)
	if val == "" || val == "-" {
		return ""
	}
	if name, _, ok := strings.Cut(val, ","); ok {
		val = strings.TrimSpace(name)
	}
	if val == "" || val == "-" {
		return ""
	}
	return val
}

func camelToSnake(s string) string {
	words := splitCamelWords(s)
	for i := range words {
		words[i] = strings.ToLower(words[i])
	}
	return strings.Join(words, "_")
}

func camelToHeader(s string) string {
	words := splitCamelWords(s)
	for i := range words {
		if len(words[i]) > 0 {
			words[i] = strings.ToUpper(words[i][:1]) + strings.ToLower(words[i][1:])
		}
	}
	return strings.Join(words, "-")
}

func fmtErrorfCall(format string, errExpr ast.Expr) *ast.CallExpr {
	return &ast.CallExpr{
		Fun: &ast.SelectorExpr{X: ast.NewIdent("fmt"), Sel: ast.NewIdent("Errorf")},
		Args: []ast.Expr{
			&ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(format)},
			errExpr,
		},
	}
}

func buildStrconvStmts(rawVar string, dstField ast.Expr, ft types.Type, paramName string, emitErr func(ast.Expr) ast.Stmt) ([]ast.Stmt, error) {
	b, ok := ft.Underlying().(*types.Basic)
	if !ok {
		return nil, fmt.Errorf("unsupported non-scalar HTTP parameter type %s", ft.String())
	}
	vIdent := ast.NewIdent("_pv")
	eIdent := ast.NewIdent("_perr")
	var call *ast.CallExpr
	var rhs ast.Expr = vIdent

	switch b.Kind() {
	case types.Int:
		call = &ast.CallExpr{Fun: &ast.SelectorExpr{X: ast.NewIdent("strconv"), Sel: ast.NewIdent("Atoi")}, Args: []ast.Expr{ast.NewIdent(rawVar)}}
	case types.Int64:
		call = &ast.CallExpr{
			Fun:  &ast.SelectorExpr{X: ast.NewIdent("strconv"), Sel: ast.NewIdent("ParseInt")},
			Args: []ast.Expr{ast.NewIdent(rawVar), &ast.BasicLit{Kind: token.INT, Value: "10"}, &ast.BasicLit{Kind: token.INT, Value: "64"}},
		}
	case types.Bool:
		call = &ast.CallExpr{Fun: &ast.SelectorExpr{X: ast.NewIdent("strconv"), Sel: ast.NewIdent("ParseBool")}, Args: []ast.Expr{ast.NewIdent(rawVar)}}
	case types.Float64:
		call = &ast.CallExpr{
			Fun:  &ast.SelectorExpr{X: ast.NewIdent("strconv"), Sel: ast.NewIdent("ParseFloat")},
			Args: []ast.Expr{ast.NewIdent(rawVar), &ast.BasicLit{Kind: token.INT, Value: "64"}},
		}
	default:
		return nil, fmt.Errorf("unsupported scalar HTTP parameter type %s", ft.String())
	}

	return []ast.Stmt{
		&ast.AssignStmt{Lhs: []ast.Expr{vIdent, eIdent}, Tok: token.DEFINE, Rhs: []ast.Expr{call}},
		&ast.IfStmt{
			Cond: &ast.BinaryExpr{X: eIdent, Op: token.NEQ, Y: ast.NewIdent("nil")},
			Body: &ast.BlockStmt{List: []ast.Stmt{
				emitErr(fmtErrorfCall(fmt.Sprintf("parse %s: %%w", paramName), eIdent)),
			}},
			Else: &ast.BlockStmt{List: []ast.Stmt{
				&ast.AssignStmt{Lhs: []ast.Expr{dstField}, Tok: token.ASSIGN, Rhs: []ast.Expr{rhs}},
			}},
		},
	}, nil
}
