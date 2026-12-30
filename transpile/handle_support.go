package transpile

import (
	"context"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"gollm/decision"
)

func stripImportPath(file *ast.File, target string) {
	quoted := `"` + target + `"`
	var newDecls []ast.Decl
	for _, d := range file.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.IMPORT {
			newDecls = append(newDecls, d)
			continue
		}
		var keep []ast.Spec
		for _, s := range gd.Specs {
			imp, ok := s.(*ast.ImportSpec)
			if ok && imp.Path != nil && imp.Path.Value == quoted {
				continue
			}
			keep = append(keep, s)
		}
		if len(keep) > 0 {
			gd.Specs = keep
			newDecls = append(newDecls, gd)
		}
	}
	file.Decls = newDecls
}

func ensureImport(file *ast.File, path string) {
	quoted := `"` + path + `"`
	for _, imp := range file.Imports {
		if imp.Path != nil && imp.Path.Value == quoted {
			return
		}
	}
	spec := &ast.ImportSpec{Path: &ast.BasicLit{Kind: token.STRING, Value: quoted}}
	for _, d := range file.Decls {
		gd, ok := d.(*ast.GenDecl)
		if ok && gd.Tok == token.IMPORT {
			gd.Specs = append(gd.Specs, spec)
			gd.Lparen = token.Pos(1)
			return
		}
	}
	gd := &ast.GenDecl{Tok: token.IMPORT, Specs: []ast.Spec{spec}}
	file.Decls = append([]ast.Decl{gd}, file.Decls...)
}

func rewriteHandleFile(ctx context.Context, file *ast.File, fset *token.FileSet, info *types.Info, alias string, filename string, r *resolver) error {
	if alias == "" {
		return nil
	}
	needFmt := false
	needErrors := false
	needHTTP := false
	sentinels := collectPackageErrSentinels(file)

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}

		// 1. Rewrite decide.Wrap(&err) markers within fn.
		errVar, found, err := extractUpstreamMarker(fn.Body, alias, fset, filename)
		if err != nil {
			return err
		}
		if found {
			sig, ok := fnResultTypes(fn, info)
			if !ok || len(sig) == 0 || !isErrorType(sig[len(sig)-1]) {
				pos := fset.Position(fn.Pos())
				return fmt.Errorf("%s:%d:%d: gollm: decide.Wrap(&%s) requires the enclosing function's last return value to be error\n  fix: add an error return, or handle the error locally with decide.Error",
					filename, pos.Line, pos.Column, errVar)
			}
			safeVars := collectSafeContextVars(fn, info)
			if rewriteUpstreamBlock(fn.Body, errVar, sig, safeVars, fset) {
				needFmt = true
			}
		}

		// 2. Rewrite decide.Error[T](err, decide.When(...)...) in return/assign statements.
		changedMany, usedHTTP, err := rewriteManyBlock(ctx, fn.Body, alias, info, fset, filename, sentinels, r)
		if err != nil {
			return err
		}
		if changedMany {
			needErrors = true
		}
		if usedHTTP {
			needHTTP = true
		}
	}

	if needFmt {
		ensureImport(file, "fmt")
	}
	if needErrors {
		ensureImport(file, "errors")
	}
	if needHTTP {
		ensureImport(file, "net/http")
	}
	return nil
}

func extractUpstreamMarker(body *ast.BlockStmt, alias string, fset *token.FileSet, filename string) (string, bool, error) {
	errVar := ""
	found := false
	var keep []ast.Stmt
	for _, stmt := range body.List {
		es, ok := stmt.(*ast.ExprStmt)
		if ok {
			if call, ok := es.X.(*ast.CallExpr); ok {
				if name, matched := matchDecideCall(call, alias); matched && name == "Wrap" {
					if len(call.Args) != 1 {
						pos := fset.Position(call.Pos())
						return "", false, fmt.Errorf("%s:%d:%d: gollm: decide.Wrap expects exactly one argument (&err)", filename, pos.Line, pos.Column)
					}
					u, ok := call.Args[0].(*ast.UnaryExpr)
					if !ok || u.Op != token.AND {
						pos := fset.Position(call.Pos())
						return "", false, fmt.Errorf("%s:%d:%d: gollm: decide.Wrap expects the address of an error variable (&err)", filename, pos.Line, pos.Column)
					}
					id, ok := u.X.(*ast.Ident)
					if !ok {
						pos := fset.Position(call.Pos())
						return "", false, fmt.Errorf("%s:%d:%d: gollm: decide.Wrap expects &err where err is a local or named-return identifier", filename, pos.Line, pos.Column)
					}
					if found && errVar != id.Name {
						pos := fset.Position(call.Pos())
						return "", false, fmt.Errorf("%s:%d:%d: gollm: multiple decide.Wrap variables (%s and %s) in one function are not supported", filename, pos.Line, pos.Column, errVar, id.Name)
					}
					errVar = id.Name
					found = true
					continue
				}
			}
		}
		keep = append(keep, stmt)
	}
	if found {
		body.List = keep
	}
	return errVar, found, nil
}

func fnResultTypes(fn *ast.FuncDecl, info *types.Info) ([]types.Type, bool) {
	if fn.Type.Results == nil || len(fn.Type.Results.List) == 0 {
		return nil, false
	}
	var out []types.Type
	for _, field := range fn.Type.Results.List {
		t := info.TypeOf(field.Type)
		if t == nil {
			return nil, false
		}
		count := len(field.Names)
		if count == 0 {
			count = 1
		}
		for range count {
			out = append(out, t)
		}
	}
	return out, true
}

func isErrorType(t types.Type) bool {
	if t == nil {
		return false
	}
	errType := types.Universe.Lookup("error").Type()
	return types.Identical(t, errType)
}

type safeVar struct {
	name string
	verb string // "%s" or "%d"
}

func collectSafeContextVars(fn *ast.FuncDecl, info *types.Info) []safeVar {
	var out []safeVar
	if fn.Type.Params == nil {
		return out
	}
	for _, field := range fn.Type.Params.List {
		t := info.TypeOf(field.Type)
		verb := scalarFormatVerb(t)
		if verb == "" {
			continue
		}
		for _, id := range field.Names {
			if isSensitiveVarName(id.Name) {
				continue
			}
			out = append(out, safeVar{name: id.Name, verb: verb})
		}
	}
	return out
}

func scalarFormatVerb(t types.Type) string {
	if t == nil {
		return ""
	}
	b, ok := t.Underlying().(*types.Basic)
	if !ok {
		return ""
	}
	switch {
	case b.Info()&types.IsString != 0:
		return "%s"
	case b.Info()&types.IsInteger != 0:
		return "%d"
	default:
		return ""
	}
}

func isSensitiveVarName(name string) bool {
	low := strings.ToLower(name)
	for _, bad := range []string{
		"token", "secret", "password", "passwd", "apikey", "api_key",
		"card", "cvv", "ssn", "email", "phone", "auth", "bearer",
		"cookie", "credential", "private", "session",
	} {
		if strings.Contains(low, bad) {
			return true
		}
	}
	return false
}

func rewriteUpstreamBlock(block *ast.BlockStmt, errVar string, resTypes []types.Type, safeVars []safeVar, fset *token.FileSet) bool {
	changed := false
	out := make([]ast.Stmt, 0, len(block.List))
	for i, stmt := range block.List {
		out = append(out, stmt)

		// Recurse into nested control-flow bodies.
		switch s := stmt.(type) {
		case *ast.IfStmt:
			if rewriteUpstreamBlock(s.Body, errVar, resTypes, safeVars, fset) {
				changed = true
			}
			if eb, ok := s.Else.(*ast.BlockStmt); ok {
				if rewriteUpstreamBlock(eb, errVar, resTypes, safeVars, fset) {
					changed = true
				}
			}
		case *ast.ForStmt:
			if rewriteUpstreamBlock(s.Body, errVar, resTypes, safeVars, fset) {
				changed = true
			}
		case *ast.RangeStmt:
			if rewriteUpstreamBlock(s.Body, errVar, resTypes, safeVars, fset) {
				changed = true
			}
		}

		as, ok := stmt.(*ast.AssignStmt)
		if !ok || !assignsErrVar(as, errVar) {
			continue
		}
		// Skip auto-wrap when the immediately following statement explicitly inspects errVar.
		if i+1 < len(block.List) && inspectsErrVar(block.List[i+1], errVar) {
			continue
		}

		callExpr := findCallInAssign(as)
		action := describeCallAction(callExpr)
		usedVars := pickCallContextVars(callExpr, safeVars)
		wrapStmt := buildWrapReturnStmt(errVar, resTypes, action, usedVars)
		out = append(out, wrapStmt)
		changed = true
	}
	block.List = out
	return changed
}

func assignsErrVar(as *ast.AssignStmt, errVar string) bool {
	if len(as.Lhs) == 0 {
		return false
	}
	last := as.Lhs[len(as.Lhs)-1]
	id, ok := last.(*ast.Ident)
	return ok && id.Name == errVar
}

func inspectsErrVar(stmt ast.Stmt, errVar string) bool {
	found := false
	switch s := stmt.(type) {
	case *ast.IfStmt:
		ast.Inspect(s.Cond, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && id.Name == errVar {
				found = true
				return false
			}
			return true
		})
	case *ast.SwitchStmt:
		if s.Tag != nil {
			ast.Inspect(s.Tag, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && id.Name == errVar {
					found = true
					return false
				}
				return true
			})
		}
		if !found && s.Body != nil {
			ast.Inspect(s.Body, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && id.Name == errVar {
					found = true
					return false
				}
				return true
			})
		}
	}
	return found
}

func findCallInAssign(as *ast.AssignStmt) *ast.CallExpr {
	if len(as.Rhs) == 0 {
		return nil
	}
	c, _ := as.Rhs[len(as.Rhs)-1].(*ast.CallExpr)
	return c
}

func describeCallAction(call *ast.CallExpr) string {
	if call == nil {
		return "operation failed"
	}
	name := ""
	switch fn := call.Fun.(type) {
	case *ast.SelectorExpr:
		name = fn.Sel.Name
	case *ast.Ident:
		name = fn.Name
	}
	if name == "" {
		return "operation failed"
	}
	words := splitCamelWords(name)
	if len(words) == 0 {
		return "operation failed"
	}
	return strings.ToLower(strings.Join(words, " "))
}

func pickCallContextVars(call *ast.CallExpr, safeVars []safeVar) []safeVar {
	if len(safeVars) == 0 {
		return nil
	}
	safeMap := make(map[string]safeVar, len(safeVars))
	for _, sv := range safeVars {
		safeMap[sv.name] = sv
	}
	var picked []safeVar
	seen := make(map[string]bool)
	if call != nil {
		for _, arg := range call.Args {
			if id, ok := arg.(*ast.Ident); ok {
				if sv, ok := safeMap[id.Name]; ok && !seen[id.Name] {
					picked = append(picked, sv)
					seen[id.Name] = true
				}
			}
		}
	}
	// If the call passed no safe scalar vars directly, include up to 2 safe function params.
	if len(picked) == 0 {
		for _, sv := range safeVars {
			picked = append(picked, sv)
			if len(picked) >= 2 {
				break
			}
		}
	}
	if len(picked) > 2 {
		picked = picked[:2]
	}
	return picked
}

func buildWrapReturnStmt(errVar string, resTypes []types.Type, action string, vars []safeVar) *ast.IfStmt {
	var fmtParts []string
	args := make([]ast.Expr, 0, 2+len(vars))
	var formatStr string
	if len(vars) == 0 {
		formatStr = action + ": %w"
	} else {
		for _, v := range vars {
			fmtParts = append(fmtParts, fmt.Sprintf("%s=%s", v.name, v.verb))
		}
		formatStr = fmt.Sprintf("%s (%s): %%w", action, strings.Join(fmtParts, " "))
	}
	args = append(args, &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(formatStr)})
	for _, v := range vars {
		args = append(args, ast.NewIdent(v.name))
	}
	args = append(args, ast.NewIdent(errVar))

	wrapCall := &ast.CallExpr{
		Fun:  &ast.SelectorExpr{X: ast.NewIdent("fmt"), Sel: ast.NewIdent("Errorf")},
		Args: args,
	}

	retExprs := make([]ast.Expr, len(resTypes))
	for i := range len(resTypes) - 1 {
		retExprs[i] = zeroValueExpr(resTypes[i])
	}
	retExprs[len(resTypes)-1] = wrapCall

	return &ast.IfStmt{
		Cond: &ast.BinaryExpr{
			X:  ast.NewIdent(errVar),
			Op: token.NEQ,
			Y:  ast.NewIdent("nil"),
		},
		Body: &ast.BlockStmt{
			List: []ast.Stmt{&ast.ReturnStmt{Results: retExprs}},
		},
	}
}

func zeroValueExpr(t types.Type) ast.Expr {
	switch u := t.Underlying().(type) {
	case *types.Pointer, *types.Slice, *types.Map, *types.Chan, *types.Signature, *types.Interface:
		return ast.NewIdent("nil")
	case *types.Basic:
		switch {
		case u.Info()&types.IsBoolean != 0:
			return ast.NewIdent("false")
		case u.Info()&types.IsString != 0:
			return &ast.BasicLit{Kind: token.STRING, Value: `""`}
		default:
			return &ast.BasicLit{Kind: token.INT, Value: "0"}
		}
	default:
		return &ast.CompositeLit{Type: ast.NewIdent(shortTypeName(t.String()))}
	}
}

type errSentinel struct {
	name string
	doc  string
	msg  string
}

func collectPackageErrSentinels(file *ast.File) []errSentinel {
	var out []errSentinel
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, sp := range gd.Specs {
			vs, ok := sp.(*ast.ValueSpec)
			if !ok {
				continue
			}
			doc := cleanDocComment(vs.Doc, vs.Comment)
			if doc == "" && len(gd.Specs) == 1 {
				doc = cleanDocComment(gd.Doc, nil)
			}
			for i, id := range vs.Names {
				if !strings.HasPrefix(id.Name, "Err") || len(id.Name) <= 3 {
					continue
				}
				msg := ""
				if i < len(vs.Values) {
					msg = extractErrMessageLit(vs.Values[i])
				}
				out = append(out, errSentinel{name: id.Name, doc: doc, msg: msg})
			}
		}
	}
	return out
}

func extractErrMessageLit(expr ast.Expr) string {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return ""
	}
	for _, arg := range call.Args {
		lit, ok := arg.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			continue
		}
		if s, err := strconv.Unquote(lit.Value); err == nil {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

var httpStatusOptions = []decision.Option{
	{Label: "http.StatusBadRequest", Description: "400 bad request: invalid input, argument, parameter, format, size, or missing required value"},
	{Label: "http.StatusUnauthorized", Description: "401 unauthorized: missing, invalid, expired, or failed authentication credentials or token"},
	{Label: "http.StatusForbidden", Description: "403 forbidden: permission denied, access disallowed, read-only, or caller lacks privilege"},
	{Label: "http.StatusNotFound", Description: "404 not found: requested resource, key, file, path, or object does not exist"},
	{Label: "http.StatusConflict", Description: "409 conflict: resource already exists, duplicate, locked, in use, closed, or state mismatch"},
	{Label: "http.StatusTooManyRequests", Description: "429 too many requests: rate limit, throttling, or quota exceeded"},
	{Label: "http.StatusInternalServerError", Description: "500 internal server error: unexpected failure, internal/system error, or unsupported server operation"},
}

func humanizeSentinelName(name string) string {
	base := strings.TrimPrefix(name, "Err")
	words := splitCamelWords(base)
	if len(words) == 0 {
		return name
	}
	return strings.ToLower(strings.Join(words, " "))
}

func classifyHTTPStatus(ctx context.Context, r *resolver, s errSentinel, loc string) (string, error) {
	if s.doc == "" && s.msg == "" {
		return "", fmt.Errorf("%s: gollm: no evidence for error sentinel %s\n  fix: add a doc comment, errors.New message, or an explicit decide.When(%s, ...) override", loc, s.name, s.name)
	}
	if r == nil || r.decider == nil {
		return "", fmt.Errorf("%s: gollm: no decider configured for error sentinel %s", loc, s.name)
	}
	msgVal := "none"
	if s.msg != "" {
		msgVal = fmt.Sprintf("%q", s.msg)
	}
	docVal := "none"
	if s.doc != "" {
		docVal = s.doc
	}
	ev := []string{
		fmt.Sprintf("message: %s", msgVal),
		fmt.Sprintf("doc: %s", docVal),
	}
	runFwdRev := func(st, in string, optsF []decision.Option) (decision.ChoiceResult, decision.ChoiceResult, decision.Probability, decision.Probability, decision.Probability, decision.Probability, error) {
		optsR := slices.Clone(optsF)
		slices.Reverse(optsR)
		rF, err := r.decider.Choice(ctx, st, in, optsF...)
		if err != nil {
			return decision.ChoiceResult{}, decision.ChoiceResult{}, 0, 0, 0, 0, fmt.Errorf("%s: gollm: model call failed for %s: %w", loc, s.name, err)
		}
		rR, err := r.decider.Choice(ctx, st, in, optsR...)
		if err != nil {
			return decision.ChoiceResult{}, decision.ChoiceResult{}, 0, 0, 0, 0, fmt.Errorf("%s: gollm: reverse model call failed for %s: %w", loc, s.name, err)
		}
		fm, rm := top2Margin(rF), top2Margin(rR)
		return rF, rR, fm, rm, (rF.Confidence + rR.Confidence) / 2, (fm + rm) / 2, nil
	}

	state := fmt.Sprintf("Error sentinel %s (%s). Choose the matching HTTP status code.", s.name, strings.Join(ev, " | "))
	instr := "Which HTTP status code best matches this error sentinel?"
	fwdOpts := slices.Clone(httpStatusOptions)

	rF, rR, fm, rm, avgConf, avgMargin, err := runFwdRev(state, instr, fwdOpts)
	if err != nil {
		return "", err
	}
	usedState, usedInstr, usedOpts := state, instr, fwdOpts
	passed := rF.Selected == rR.Selected && avgConf >= r.minConfidence && avgMargin >= r.minMargin

	if !passed && !r.deferOnAmbig && r.modelName != "" {
		phrase := humanizeSentinelName(s.name)
		altViews := []struct {
			st   string
			in   string
			opts []decision.Option
		}{
			{
				st:   fmt.Sprintf("Error sentinel %s (%q: %s). Map this Go error to an HTTP status code.", s.name, phrase, strings.Join(ev, " | ")),
				in:   fmt.Sprintf("What HTTP status code should be returned for %q?", phrase),
				opts: fwdOpts,
			},
			{
				st:   fmt.Sprintf("Error sentinel %s represents %s. An HTTP API returns this error.", s.name, strings.Join(ev, "; ")),
				in:   "Select the single best HTTP status code for this API error.",
				opts: fwdOpts,
			},
			{
				st: fmt.Sprintf("Error sentinel %s (%s). Choose the HTTP status code.", s.name, strings.Join(ev, " | ")),
				in: "Which HTTP status code matches this error?",
				opts: []decision.Option{
					{Label: "http.StatusBadRequest", Description: "400 invalid input or bad request"},
					{Label: "http.StatusUnauthorized", Description: "401 authentication failed or invalid credentials"},
					{Label: "http.StatusForbidden", Description: "403 forbidden or permission denied"},
					{Label: "http.StatusNotFound", Description: "404 not found or does not exist"},
					{Label: "http.StatusConflict", Description: "409 conflict, duplicate, locked, or state error"},
					{Label: "http.StatusTooManyRequests", Description: "429 rate limit or quota exceeded"},
					{Label: "http.StatusInternalServerError", Description: "500 internal error or unexpected failure"},
				},
			},
		}
		for _, v := range altViews {
			rFB, rRB, fmB, rmB, acB, amB, errB := runFwdRev(v.st, v.in, v.opts)
			if errB == nil && rFB.Selected == rRB.Selected && acB >= r.minConfidence && amB >= r.minMargin {
				rF, rR, fm, rm, avgConf, avgMargin = rFB, rRB, fmB, rmB, acB, amB
				usedState, usedInstr, usedOpts = v.st, v.in, v.opts
				passed = true
				break
			}
		}
	}

	r.traces = append(r.traces, Trace{
		Location: loc, Dest: s.name + " -> http.Status", SrcType: "error",
		Selected: rF.Selected, Method: "model", Model: r.modelName,
		State: usedState, Instructions: usedInstr, Options: usedOpts,
		FwdSelected: rF.Selected, RevSelected: rR.Selected,
		FwdConf: rF.Confidence, RevConf: rR.Confidence,
		FwdMargin: fm, RevMargin: rm,
	})
	if !passed {
		return "", fmt.Errorf("%s: gollm: ambiguous HTTP status for %s (fwd=%s@%.2f rev=%s@%.2f, floors=%.2f/%.2f)\n  fix: add an explicit decide.When(%s, http.Status...) override",
			loc, s.name, rF.Selected, rF.Confidence, rR.Selected, rR.Confidence, r.minConfidence, r.minMargin, s.name)
	}
	return rF.Selected, nil
}

func rewriteManyBlock(ctx context.Context, block *ast.BlockStmt, alias string, info *types.Info, fset *token.FileSet, filename string, sentinels []errSentinel, r *resolver) (bool, bool, error) {
	changed := false
	usedHTTP := false
	out := make([]ast.Stmt, 0, len(block.List))
	for _, stmt := range block.List {
		// Check: return decide.Error[T](err, decide.When(k, v)...)
		if ret, ok := stmt.(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
			if call, ok := ret.Results[0].(*ast.CallExpr); ok {
				if name, matched := matchDecideCall(call, alias); matched && name == "Error" {
					sw, uHTTP, err := buildManySwitch(ctx, call, alias, nil, info, fset, filename, sentinels, r)
					if err != nil {
						return false, false, err
					}
					out = append(out, sw)
					changed = true
					usedHTTP = usedHTTP || uHTTP
					continue
				}
			}
		}
		// Check: v := decide.Error[T](err, decide.When(k, v)...)
		if as, ok := stmt.(*ast.AssignStmt); ok && len(as.Lhs) == 1 && len(as.Rhs) == 1 {
			if call, ok := as.Rhs[0].(*ast.CallExpr); ok {
				if name, matched := matchDecideCall(call, alias); matched && name == "Error" {
					targetID, ok := as.Lhs[0].(*ast.Ident)
					if ok {
						resType := info.TypeOf(call)
						if resType != nil && as.Tok == token.DEFINE {
							out = append(out, &ast.DeclStmt{
								Decl: &ast.GenDecl{
									Tok: token.VAR,
									Specs: []ast.Spec{
										&ast.ValueSpec{
											Names: []*ast.Ident{ast.NewIdent(targetID.Name)},
											Type:  ast.NewIdent(shortTypeName(resType.String())),
										},
									},
								},
							})
						}
						sw, uHTTP, err := buildManySwitch(ctx, call, alias, targetID, info, fset, filename, sentinels, r)
						if err != nil {
							return false, false, err
						}
						out = append(out, sw)
						changed = true
						usedHTTP = usedHTTP || uHTTP
						continue
					}
				}
			}
		}
		out = append(out, stmt)
	}
	block.List = out
	return changed, usedHTTP, nil
}

func isHTTPStatusType(call *ast.CallExpr, info *types.Info) bool {
	if t := info.TypeOf(call); t != nil {
		if b, ok := t.Underlying().(*types.Basic); !ok || b.Kind() != types.Int {
			return false
		}
	}
	for _, arg := range call.Args[1:] {
		if rc, ok := arg.(*ast.CallExpr); ok && len(rc.Args) == 2 {
			if sel, ok := rc.Args[1].(*ast.SelectorExpr); ok {
				if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "http" && strings.HasPrefix(sel.Sel.Name, "Status") {
					return true
				}
			}
		}
	}
	return false
}

func buildManySwitch(ctx context.Context, call *ast.CallExpr, alias string, assignTo *ast.Ident, info *types.Info, fset *token.FileSet, filename string, sentinels []errSentinel, r *resolver) (*ast.SwitchStmt, bool, error) {
	if len(call.Args) < 1 {
		pos := fset.Position(call.Pos())
		return nil, false, fmt.Errorf("%s:%d:%d: gollm: decide.Error expects at least the error argument", filename, pos.Line, pos.Column)
	}
	errExpr := call.Args[0]
	var clauses []ast.Stmt
	overridden := make(map[string]bool)
	usedHTTP := false

	for _, ruleArg := range call.Args[1:] {
		rc, ok := ruleArg.(*ast.CallExpr)
		if !ok {
			pos := fset.Position(ruleArg.Pos())
			return nil, false, fmt.Errorf("%s:%d:%d: gollm: decide.Error override must be decide.When(target, value)", filename, pos.Line, pos.Column)
		}
		if name, matched := matchDecideCall(rc, alias); !matched || name != "When" || len(rc.Args) != 2 {
			pos := fset.Position(rc.Pos())
			return nil, false, fmt.Errorf("%s:%d:%d: gollm: decide.Error override must be decide.When(target, value)", filename, pos.Line, pos.Column)
		}
		if id, ok := rc.Args[0].(*ast.Ident); ok {
			overridden[id.Name] = true
		}
		cond := &ast.CallExpr{
			Fun:  &ast.SelectorExpr{X: ast.NewIdent("errors"), Sel: ast.NewIdent("Is")},
			Args: []ast.Expr{stripExprPos(errExpr), stripExprPos(rc.Args[0])},
		}
		var body ast.Stmt
		valExpr := stripExprPos(rc.Args[1])
		if assignTo != nil {
			body = &ast.AssignStmt{Lhs: []ast.Expr{ast.NewIdent(assignTo.Name)}, Tok: token.ASSIGN, Rhs: []ast.Expr{valExpr}}
		} else {
			body = &ast.ReturnStmt{Results: []ast.Expr{valExpr}}
		}
		clauses = append(clauses, &ast.CaseClause{List: []ast.Expr{cond}, Body: []ast.Stmt{body}})
	}

	// Infer unmentioned package Err* sentinels via COBA when mapping to HTTP status codes.
	if len(sentinels) > 0 && isHTTPStatusType(call, info) {
		pos := fset.Position(call.Pos())
		loc := fmt.Sprintf("%s:%d:%d", filename, pos.Line, pos.Column)
		for _, s := range sentinels {
			if overridden[s.name] {
				continue
			}
			statusConst, err := classifyHTTPStatus(ctx, r, s, loc)
			if err != nil {
				return nil, false, err
			}
			pkgName, constName, _ := strings.Cut(statusConst, ".")
			valExpr := &ast.SelectorExpr{X: ast.NewIdent(pkgName), Sel: ast.NewIdent(constName)}
			cond := &ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: ast.NewIdent("errors"), Sel: ast.NewIdent("Is")},
				Args: []ast.Expr{stripExprPos(errExpr), ast.NewIdent(s.name)},
			}
			var body ast.Stmt
			if assignTo != nil {
				body = &ast.AssignStmt{Lhs: []ast.Expr{ast.NewIdent(assignTo.Name)}, Tok: token.ASSIGN, Rhs: []ast.Expr{valExpr}}
			} else {
				body = &ast.ReturnStmt{Results: []ast.Expr{valExpr}}
			}
			clauses = append(clauses, &ast.CaseClause{List: []ast.Expr{cond}, Body: []ast.Stmt{body}})
			usedHTTP = true
		}
	}

	// Default clause returns zero value (or leaves assigned var at zero value).
	if assignTo == nil {
		resType := info.TypeOf(call)
		z := ast.Expr(ast.NewIdent("nil"))
		if usedHTTP {
			z = &ast.SelectorExpr{X: ast.NewIdent("http"), Sel: ast.NewIdent("StatusInternalServerError")}
		} else if resType != nil {
			z = zeroValueExpr(resType)
		}
		clauses = append(clauses, &ast.CaseClause{
			Body: []ast.Stmt{&ast.ReturnStmt{Results: []ast.Expr{z}}},
		})
	}

	return &ast.SwitchStmt{Body: &ast.BlockStmt{List: clauses}}, usedHTTP, nil
}

func stripExprPos(expr ast.Expr) ast.Expr {
	ast.Inspect(expr, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.Ident:
			x.NamePos = token.NoPos
		case *ast.BasicLit:
			x.ValuePos = token.NoPos
		case *ast.CallExpr:
			x.Lparen = token.NoPos
			x.Rparen = token.NoPos
		case *ast.CompositeLit:
			x.Lbrace = token.NoPos
			x.Rbrace = token.NoPos
		}
		return true
	})
	return expr
}
