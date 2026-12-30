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

type gatherFetcherSpec struct {
	idx      int
	expr     ast.Expr
	callExpr ast.Expr // either expr directly or a hoisted _gNFnK ident
	label    string   // human-readable label (e.g. "fetchProfile" or "svc.GetBilling")
	doc      string   // AST doc comment extracted from fetcher declaration
	sig      *types.Signature
	resType  types.Type
	resVar   string // disjoint result var _gNResK
	isPtr    bool
	inVars   []string // captured input vars _gNInM for non-context params (index aligned with param 1..N)
}

type gatherRoot struct {
	expr      ast.Expr
	resIdx    int // -1 for src, 0..K-1 for fetcher results
	isPtr     bool
	label     string
	doc       string
	ownerType types.Type
}

type gatherCandidate struct {
	path        string // unique option label (e.g. "fetchProfile.DisplayName" or "req.UserID")
	ownerStruct string // struct type name owning the leaf field (empty for whole-value candidates)
	leafField   string // leaf field name (empty for whole-value candidates)
	depth       int    // 0 = whole value, 1 = direct field, 2+ = nested field
	plan        *planNode
	root        gatherRoot
	hasTag      bool
	tag         string
	written     string
	used        string
	doc         string
}

func (e *emitter) rewriteDecideGatherStmt(stmt ast.Stmt, hoisted *[]ast.Stmt) (ast.Stmt, bool, error) {
	switch s := stmt.(type) {
	case *ast.ReturnStmt:
		if len(s.Results) == 1 {
			if call, ok := s.Results[0].(*ast.CallExpr); ok {
				if method, matched := matchDecideCall(call, e.decideAlias); matched && method == "Fetch" {
					out, err := e.rewriteDecideGather(call, nil, token.ILLEGAL, hoisted)
					return out, true, err
				}
			}
		}
	case *ast.AssignStmt:
		if len(s.Lhs) == 2 && len(s.Rhs) == 1 {
			if call, ok := s.Rhs[0].(*ast.CallExpr); ok {
				if method, matched := matchDecideCall(call, e.decideAlias); matched && method == "Fetch" {
					out, err := e.rewriteDecideGather(call, s.Lhs, s.Tok, hoisted)
					return out, true, err
				}
			}
		}
	}
	return stmt, false, nil
}

func (e *emitter) rewriteDecideGather(call *ast.CallExpr, assignLhs []ast.Expr, assignTok token.Token, hoisted *[]ast.Stmt) (ast.Stmt, error) {
	loc := e.loc(call.Pos())
	if len(call.Args) < 3 {
		return nil, fmt.Errorf("%s: gollm: decide.Fetch requires at least (ctx, src, fetcher1, ...)", loc)
	}

	// Extract Dst type from the call's tuple return type (Dst, error).
	tuple, ok := e.info.TypeOf(call).(*types.Tuple)
	if !ok || tuple.Len() != 2 {
		return nil, fmt.Errorf("%s: gollm: decide.Fetch: could not determine (Dst, error) return type", loc)
	}
	dstType := tuple.At(0).Type()
	dstStruct, ok := dstType.Underlying().(*types.Struct)
	if !ok {
		return nil, fmt.Errorf("%s: gollm: decide.Fetch: destination type %s must be a struct", loc, e.res.ts(dstType))
	}

	// Validate ctx argument implements context.Context.
	ctxIface, err := lookupContextInterface()
	if err != nil {
		return nil, fmt.Errorf("%s: gollm: %w", loc, err)
	}
	ctxArg := call.Args[0]
	ctxArgType := e.info.TypeOf(ctxArg)
	if ctxArgType == nil || !types.Implements(ctxArgType, ctxIface) {
		return nil, fmt.Errorf("%s: gollm: decide.Fetch: first argument must implement context.Context (got %s)", loc, e.res.ts(ctxArgType))
	}

	srcArg := call.Args[1]
	srcType := e.info.TypeOf(srcArg)
	if srcType == nil {
		return nil, fmt.Errorf("%s: gollm: decide.Fetch: could not determine source type", loc)
	}

	// Partition trailing arguments into fetchers and optional trailing Dst{...} override literal.
	restArgs := call.Args[2:]
	var overrideLit *ast.CompositeLit
	if len(restArgs) > 0 {
		if lit, isLit := restArgs[len(restArgs)-1].(*ast.CompositeLit); isLit {
			litType := e.info.TypeOf(lit)
			if litType == nil || !types.AssignableTo(litType, dstType) {
				return nil, fmt.Errorf("%s: gollm: decide.Fetch: trailing override literal must be assignable to %s (got %s)", loc, e.res.ts(dstType), e.res.ts(litType))
			}
			overrideLit = lit
			restArgs = restArgs[:len(restArgs)-1]
		}
	}
	if len(restArgs) == 0 {
		return nil, fmt.Errorf("%s: gollm: decide.Fetch requires at least one fetcher function", loc)
	}

	prefix := e.nextTmp("g")
	labelCounts := make(map[string]int, len(restArgs))
	fetchers := make([]*gatherFetcherSpec, len(restArgs))
	var preStmts []ast.Stmt

	// Validate all fetcher signatures upfront.
	for i, arg := range restArgs {
		argType := e.info.TypeOf(arg)
		argLoc := e.loc(arg.Pos())
		if argType == nil {
			return nil, fmt.Errorf("%s: gollm: decide.Fetch: could not determine fetcher #%d type", argLoc, i)
		}
		sig, ok := argType.Underlying().(*types.Signature)
		if !ok {
			return nil, fmt.Errorf("%s: gollm: decide.Fetch: argument #%d must be a function func(context.Context, ...) (T, error), got %s", argLoc, i+3, e.res.ts(argType))
		}
		if sig.Variadic() {
			return nil, fmt.Errorf("%s: gollm: decide.Fetch: fetcher #%d (%s) cannot be variadic", argLoc, i, e.res.ts(sig))
		}
		if sig.Params().Len() < 1 {
			return nil, fmt.Errorf("%s: gollm: decide.Fetch: fetcher #%d must take context.Context as its first parameter", argLoc, i)
		}
		param0Type := sig.Params().At(0).Type()
		if !types.AssignableTo(ctxIface, param0Type) {
			return nil, fmt.Errorf("%s: gollm: decide.Fetch: fetcher #%d first parameter must accept context.Context (got %s)", argLoc, i, e.res.ts(param0Type))
		}
		if sig.Results().Len() != 2 || !isErrorType(sig.Results().At(1).Type()) {
			return nil, fmt.Errorf("%s: gollm: decide.Fetch: fetcher #%d must return (T, error), got %s", argLoc, i, e.res.ts(sig))
		}

		label := describeFetcherExpr(arg, i)
		labelCounts[label]++
		if labelCounts[label] > 1 {
			label = fmt.Sprintf("%s#%d", label, labelCounts[label])
		}
		doc := e.lookupFetcherDoc(arg)

		resType := sig.Results().At(0).Type()
		_, isPtr := resType.Underlying().(*types.Pointer)

		callExpr := cloneExpr(arg)
		if !isSimpleCallableExpr(arg) {
			fnVar := fmt.Sprintf("%sFn%d", prefix, i)
			preStmts = append(preStmts, &ast.AssignStmt{
				Lhs: []ast.Expr{ast.NewIdent(fnVar)},
				Tok: token.DEFINE,
				Rhs: []ast.Expr{arg},
			})
			callExpr = ast.NewIdent(fnVar)
		}

		fetchers[i] = &gatherFetcherSpec{
			idx:      i,
			expr:     arg,
			callExpr: callExpr,
			label:    label,
			doc:      doc,
			sig:      sig,
			resType:  resType,
			resVar:   fmt.Sprintf("%sRes%d", prefix, i),
			isPtr:    isPtr,
		}
	}

	// Stage A: bind each non-context parameter of each fetcher from src and capture into _gNInM before spawning goroutines.
	srcLabel := describeSrcExpr(srcArg)
	srcRoot := gatherRoot{
		expr:      cloneExpr(srcArg),
		resIdx:    -1,
		isPtr:     isPointerType(srcType),
		label:     srcLabel,
		ownerType: srcType,
	}
	inSeq := 0
	for _, fn := range fetchers {
		numParams := fn.sig.Params().Len()
		if numParams <= 1 {
			continue
		}
		fn.inVars = make([]string, 0, numParams-1)
		for pIdx := 1; pIdx < numParams; pIdx++ {
			param := fn.sig.Params().At(pIdx)
			paramName := param.Name()
			if paramName == "_" {
				paramName = ""
			}
			destLabel := fn.label
			if paramName != "" {
				destLabel = fn.label + "." + paramName
			} else {
				destLabel = fmt.Sprintf("%s.arg%d", fn.label, pIdx)
			}

			cands := e.collectGatherCandidates([]gatherRoot{srcRoot}, param.Type())
			if len(cands) == 0 {
				return nil, fmt.Errorf("%s: gollm: decide.Fetch: cannot bind parameter %s (%s) from %s",
					e.loc(fn.expr.Pos()), destLabel, e.res.ts(param.Type()), e.res.ts(srcType))
			}

			chosen, err := e.res.resolveGatherChoice(
				e.ctx,
				e.loc(fn.expr.Pos()),
				destLabel,
				paramName,
				param.Type(),
				[]string{e.res.ts(srcType)},
				cands,
				nil,
				false,
				true, // allow case-insensitive exact match for parameter names (e.g. userID -> UserID)
				fn.doc,
				fmt.Sprintf("Calling %s to gather data. Need argument: %s.", fn.label, humanizeTarget(destLabel)),
			)
			if err != nil {
				return nil, err
			}

			inVar := fmt.Sprintf("%sIn%d", prefix, inSeq)
			inSeq++
			valExpr := e.emitPlan(chosen.plan, cloneExpr(chosen.root.expr), &preStmts)
			preStmts = append(preStmts, &ast.AssignStmt{
				Lhs: []ast.Expr{ast.NewIdent(inVar)},
				Tok: token.DEFINE,
				Rhs: []ast.Expr{valExpr},
			})
			fn.inVars = append(fn.inVars, inVar)
		}
	}

	// Build candidate pool for Stage B: {src, _gNRes0, _gNRes1, ...}.
	poolRoots := make([]gatherRoot, 0, 1+len(fetchers))
	poolRoots = append(poolRoots, srcRoot)
	poolTypeNames := make([]string, 0, 1+len(fetchers))
	poolTypeNames = append(poolTypeNames, e.res.ts(srcType))
	for _, fn := range fetchers {
		poolRoots = append(poolRoots, gatherRoot{
			expr:      ast.NewIdent(fn.resVar),
			resIdx:    fn.idx,
			isPtr:     fn.isPtr,
			label:     fn.label,
			doc:       fn.doc,
			ownerType: fn.resType,
		})
		poolTypeNames = append(poolTypeNames, e.res.ts(fn.resType))
	}

	// Inspect explicit overrides on trailing Dst{...}.
	var overrideElts []ast.Expr
	var overrideHoisted []ast.Stmt
	overridden := make(map[string]bool)
	if overrideLit != nil {
		if _, err := e.rewriteCompositeLit(overrideLit, &overrideHoisted); err != nil {
			return nil, err
		}
		for _, elt := range overrideLit.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				if id, ok := kv.Key.(*ast.Ident); ok {
					overridden[id.Name] = true
				}
			}
		}
		overrideElts = overrideLit.Elts
	}

	// Stage B: hydrate every exported, non-overridden field of Dst from the combined pool.
	var targetFields []*types.Var
	for i := range dstStruct.NumFields() {
		f := dstStruct.Field(i)
		if !f.Exported() || overridden[f.Name()] {
			continue
		}
		targetFields = append(targetFields, f)
	}

	chosenFields := make([]*gatherCandidate, len(targetFields))
	claimed := make(map[string]bool)
	resolvedCount := 0

	// Seed claimed with unique exact direct matches.
	for _, f := range targetFields {
		cands := e.collectGatherCandidates(poolRoots, f.Type())
		if path, ok := uniqueExactMatchPath(cands, f.Name(), false); ok {
			claimed[path] = true
		}
	}

	runDetPass := func() {
		for {
			progressed := false
			for i, f := range targetFields {
				if chosenFields[i] != nil {
					continue
				}
				cands := e.collectGatherCandidates(poolRoots, f.Type())
				if len(cands) == 0 {
					continue
				}
				fieldLabel := e.res.ts(dstType) + "." + f.Name()
				ch, err := e.res.resolveGatherChoice(
					e.ctx, loc, fieldLabel, f.Name(), f.Type(), poolTypeNames,
					cands, claimed, true, false, "", "",
				)
				if err == nil {
					chosenFields[i] = ch
					resolvedCount++
					progressed = true
				}
			}
			if !progressed {
				break
			}
		}
	}

	runDetPass()

	for resolvedCount < len(targetFields) {
		madeProgress := false
		var firstErr error
		prevClaimed := len(claimed)
		for i, f := range targetFields {
			if chosenFields[i] != nil {
				continue
			}
			fieldLabel := e.res.ts(dstType) + "." + f.Name()
			cands := e.collectGatherCandidates(poolRoots, f.Type())
			if len(cands) == 0 {
				return nil, fmt.Errorf("%s: gollm: decide.Fetch: no candidate in {%s} can supply %s (%s)",
					loc, strings.Join(poolTypeNames, ", "), fieldLabel, e.res.ts(f.Type()))
			}
			ch, err := e.res.resolveGatherChoice(
				e.ctx, loc, fieldLabel, f.Name(), f.Type(), poolTypeNames,
				cands, claimed, false, false, "", "",
			)
			if err == nil {
				chosenFields[i] = ch
				resolvedCount++
				madeProgress = true
				runDetPass()
			} else if firstErr == nil {
				firstErr = err
			}
		}
		if !madeProgress || len(claimed) == prevClaimed {
			if firstErr != nil {
				return nil, firstErr
			}
			break
		}
	}

	// Track which pointer fetcher results are dereferenced during hydration.
	derefUsed := make([]bool, len(fetchers))
	var fieldElts []ast.Expr
	var hydrateHoisted []ast.Stmt
	for i, f := range targetFields {
		ch := chosenFields[i]
		if ch == nil {
			return nil, fmt.Errorf("%s: gollm: decide.Fetch: failed to resolve field %s.%s", loc, e.res.ts(dstType), f.Name())
		}
		if ch.root.resIdx >= 0 && ch.root.isPtr && planDerefsRoot(ch.plan) {
			derefUsed[ch.root.resIdx] = true
		}
		valExpr := e.emitPlan(ch.plan, cloneExpr(ch.root.expr), &hydrateHoisted)
		fieldElts = append(fieldElts, &ast.KeyValueExpr{
			Key:   ast.NewIdent(f.Name()),
			Value: valExpr,
		})
	}
	hydrateHoisted = append(hydrateHoisted, overrideHoisted...)
	fieldElts = append(fieldElts, overrideElts...)

	// Ensure stdlib imports (context, sync, fmt) without duplicating.
	ctxPkg := ensureGatherImport(e.file, "context")
	syncPkg := ensureGatherImport(e.file, "sync")
	fmtPkg := ensureGatherImport(e.file, "fmt")

	// Emit race-free scatter-gather code using stdlib sync.WaitGroup + sync.Once + context.WithCancel.
	ctxVar := prefix + "Ctx"
	cancelVar := prefix + "Cancel"
	onceVar := prefix + "Once"
	errVar := prefix + "Err"
	wgVar := prefix + "WG"

	*hoisted = append(*hoisted, preStmts...)

	// _gNCtx, _gNCancel := context.WithCancel(ctx)
	*hoisted = append(*hoisted, &ast.AssignStmt{
		Lhs: []ast.Expr{ast.NewIdent(ctxVar), ast.NewIdent(cancelVar)},
		Tok: token.DEFINE,
		Rhs: []ast.Expr{
			&ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: ast.NewIdent(ctxPkg), Sel: ast.NewIdent("WithCancel")},
				Args: []ast.Expr{cloneExpr(ctxArg)},
			},
		},
	})
	// defer _gNCancel()
	*hoisted = append(*hoisted, &ast.DeferStmt{
		Call: &ast.CallExpr{Fun: ast.NewIdent(cancelVar)},
	})

	// var ( _gNRes0 T0; ...; _gNOnce sync.Once; _gNErr error; _gNWG sync.WaitGroup )
	var specs []ast.Spec
	for _, fn := range fetchers {
		specs = append(specs, &ast.ValueSpec{
			Names: []*ast.Ident{ast.NewIdent(fn.resVar)},
			Type:  mustParseExpr(e.res.ts(fn.resType)),
		})
	}
	specs = append(specs,
		&ast.ValueSpec{
			Names: []*ast.Ident{ast.NewIdent(onceVar)},
			Type:  &ast.SelectorExpr{X: ast.NewIdent(syncPkg), Sel: ast.NewIdent("Once")},
		},
		&ast.ValueSpec{
			Names: []*ast.Ident{ast.NewIdent(errVar)},
			Type:  ast.NewIdent("error"),
		},
		&ast.ValueSpec{
			Names: []*ast.Ident{ast.NewIdent(wgVar)},
			Type:  &ast.SelectorExpr{X: ast.NewIdent(syncPkg), Sel: ast.NewIdent("WaitGroup")},
		},
	)
	*hoisted = append(*hoisted, &ast.DeclStmt{
		Decl: &ast.GenDecl{Tok: token.VAR, Lparen: token.Pos(1), Specs: specs},
	})

	// _gNWG.Add(len(fetchers))
	*hoisted = append(*hoisted, &ast.ExprStmt{
		X: &ast.CallExpr{
			Fun:  &ast.SelectorExpr{X: ast.NewIdent(wgVar), Sel: ast.NewIdent("Add")},
			Args: []ast.Expr{&ast.BasicLit{Kind: token.INT, Value: strconv.Itoa(len(fetchers))}},
		},
	})

	// Spawn one goroutine per fetcher, writing strictly to its disjoint _gNResK.
	for _, fn := range fetchers {
		callArgs := make([]ast.Expr, 0, 1+len(fn.inVars))
		callArgs = append(callArgs, ast.NewIdent(ctxVar))
		for _, inVar := range fn.inVars {
			callArgs = append(callArgs, ast.NewIdent(inVar))
		}
		errMsg := fmt.Sprintf("%s: %%w", fn.label)
		goBody := []ast.Stmt{
			&ast.DeferStmt{
				Call: &ast.CallExpr{Fun: &ast.SelectorExpr{X: ast.NewIdent(wgVar), Sel: ast.NewIdent("Done")}},
			},
			&ast.AssignStmt{
				Lhs: []ast.Expr{ast.NewIdent("_v"), ast.NewIdent("_e")},
				Tok: token.DEFINE,
				Rhs: []ast.Expr{&ast.CallExpr{Fun: cloneExpr(fn.callExpr), Args: callArgs}},
			},
			&ast.IfStmt{
				Cond: &ast.BinaryExpr{X: ast.NewIdent("_e"), Op: token.NEQ, Y: ast.NewIdent("nil")},
				Body: &ast.BlockStmt{
					List: []ast.Stmt{
						&ast.ExprStmt{
							X: &ast.CallExpr{
								Fun: &ast.SelectorExpr{X: ast.NewIdent(onceVar), Sel: ast.NewIdent("Do")},
								Args: []ast.Expr{
									&ast.FuncLit{
										Type: &ast.FuncType{Params: &ast.FieldList{}},
										Body: &ast.BlockStmt{
											List: []ast.Stmt{
												&ast.AssignStmt{
													Lhs: []ast.Expr{ast.NewIdent(errVar)},
													Tok: token.ASSIGN,
													Rhs: []ast.Expr{
														&ast.CallExpr{
															Fun: &ast.SelectorExpr{X: ast.NewIdent(fmtPkg), Sel: ast.NewIdent("Errorf")},
															Args: []ast.Expr{
																&ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(errMsg)},
																ast.NewIdent("_e"),
															},
														},
													},
												},
												&ast.ExprStmt{X: &ast.CallExpr{Fun: ast.NewIdent(cancelVar)}},
											},
										},
									},
								},
							},
						},
						&ast.ReturnStmt{},
					},
				},
			},
			&ast.AssignStmt{
				Lhs: []ast.Expr{ast.NewIdent(fn.resVar)},
				Tok: token.ASSIGN,
				Rhs: []ast.Expr{ast.NewIdent("_v")},
			},
		}
		*hoisted = append(*hoisted, &ast.GoStmt{
			Call: &ast.CallExpr{
				Fun: &ast.FuncLit{
					Type: &ast.FuncType{Params: &ast.FieldList{}},
					Body: &ast.BlockStmt{List: goBody},
				},
			},
		})
	}

	// _gNWG.Wait()
	*hoisted = append(*hoisted, &ast.ExprStmt{
		X: &ast.CallExpr{Fun: &ast.SelectorExpr{X: ast.NewIdent(wgVar), Sel: ast.NewIdent("Wait")}},
	})

	dstTypeExpr := mustParseExpr(e.res.ts(dstType))
	dstLit := &ast.CompositeLit{
		Type: dstTypeExpr,
		Elts: fieldElts,
	}

	if assignLhs == nil {
		// Return form: fail fast on _gNErr and nil-check any dereferenced pointer result.
		*hoisted = append(*hoisted, &ast.IfStmt{
			Cond: &ast.BinaryExpr{X: ast.NewIdent(errVar), Op: token.NEQ, Y: ast.NewIdent("nil")},
			Body: &ast.BlockStmt{
				List: []ast.Stmt{
					&ast.ReturnStmt{
						Results: []ast.Expr{&ast.CompositeLit{Type: mustParseExpr(e.res.ts(dstType))}, ast.NewIdent(errVar)},
					},
				},
			},
		})
		for _, fn := range fetchers {
			if !derefUsed[fn.idx] {
				continue
			}
			nilMsg := fmt.Sprintf("%s: returned nil", fn.label)
			*hoisted = append(*hoisted, &ast.IfStmt{
				Cond: &ast.BinaryExpr{X: ast.NewIdent(fn.resVar), Op: token.EQL, Y: ast.NewIdent("nil")},
				Body: &ast.BlockStmt{
					List: []ast.Stmt{
						&ast.ReturnStmt{
							Results: []ast.Expr{
								&ast.CompositeLit{Type: mustParseExpr(e.res.ts(dstType))},
								&ast.CallExpr{
									Fun:  &ast.SelectorExpr{X: ast.NewIdent(fmtPkg), Sel: ast.NewIdent("Errorf")},
									Args: []ast.Expr{&ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(nilMsg)}},
								},
							},
						},
					},
				},
			})
		}
		*hoisted = append(*hoisted, hydrateHoisted...)
		return &ast.ReturnStmt{
			Results: []ast.Expr{dstLit, ast.NewIdent("nil")},
		}, nil
	}

	// Assignment form: guard nil-checks and hydration behind _gNErr == nil so enclosing
	// function does not need to return (Dst, error).
	for _, fn := range fetchers {
		if !derefUsed[fn.idx] {
			continue
		}
		nilMsg := fmt.Sprintf("%s: returned nil", fn.label)
		*hoisted = append(*hoisted, &ast.IfStmt{
			Cond: &ast.BinaryExpr{
				X:  &ast.BinaryExpr{X: ast.NewIdent(errVar), Op: token.EQL, Y: ast.NewIdent("nil")},
				Op: token.LAND,
				Y:  &ast.BinaryExpr{X: ast.NewIdent(fn.resVar), Op: token.EQL, Y: ast.NewIdent("nil")},
			},
			Body: &ast.BlockStmt{
				List: []ast.Stmt{
					&ast.AssignStmt{
						Lhs: []ast.Expr{ast.NewIdent(errVar)},
						Tok: token.ASSIGN,
						Rhs: []ast.Expr{
							&ast.CallExpr{
								Fun:  &ast.SelectorExpr{X: ast.NewIdent(fmtPkg), Sel: ast.NewIdent("Errorf")},
								Args: []ast.Expr{&ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(nilMsg)}},
							},
						},
					},
				},
			},
		})
	}
	outVar := prefix + "Out"
	*hoisted = append(*hoisted, &ast.DeclStmt{
		Decl: &ast.GenDecl{
			Tok: token.VAR,
			Specs: []ast.Spec{
				&ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent(outVar)}, Type: mustParseExpr(e.res.ts(dstType))},
			},
		},
	})
	assignBody := append(hydrateHoisted, &ast.AssignStmt{
		Lhs: []ast.Expr{ast.NewIdent(outVar)},
		Tok: token.ASSIGN,
		Rhs: []ast.Expr{dstLit},
	})
	*hoisted = append(*hoisted, &ast.IfStmt{
		Cond: &ast.BinaryExpr{X: ast.NewIdent(errVar), Op: token.EQL, Y: ast.NewIdent("nil")},
		Body: &ast.BlockStmt{List: assignBody},
	})
	return &ast.AssignStmt{
		Lhs: assignLhs,
		Tok: assignTok,
		Rhs: []ast.Expr{ast.NewIdent(outVar), ast.NewIdent(errVar)},
	}, nil
}

func (e *emitter) collectGatherCandidates(roots []gatherRoot, dstType types.Type) []gatherCandidate {
	var out []gatherCandidate
	seenPath := make(map[string]bool)
	add := func(c gatherCandidate) {
		if seenPath[c.path] {
			return
		}
		seenPath[c.path] = true
		out = append(out, c)
	}

	for _, root := range roots {
		// Whole-value candidate (direct assignability, *T -> T deref, or T -> *T addr).
		if p := directAdaptPlan(root.ownerType, dstType); p != nil {
			add(gatherCandidate{
				path:  root.label,
				depth: 0,
				plan:  p,
				root:  root,
				doc:   root.doc,
			})
		}

		// Struct leaf enumeration (handles both Struct and *Struct roots).
		structType := root.ownerType
		derefNeeded := false
		if ptr, ok := structType.Underlying().(*types.Pointer); ok {
			if _, isSt := ptr.Elem().Underlying().(*types.Struct); isSt {
				structType = ptr.Elem()
				derefNeeded = true
			}
		}
		if _, isSt := structType.Underlying().(*types.Struct); isSt {
			leaves := enumerateLeaves(structType, dstType, e.res.maxDepth, 1, e.res.pkg, map[types.Type]bool{})
			for _, lf := range leaves {
				p := lf.plan
				if derefNeeded {
					p = &planNode{kind: planDeref, dstType: structType, next: p}
				}
				add(gatherCandidate{
					path:        root.label + "." + lf.path,
					ownerStruct: lf.ownerStruct,
					leafField:   lf.leafField,
					depth:       lf.depth,
					plan:        p,
					root:        root,
					doc:         root.doc,
				})
			}
		}
	}
	return out
}

func (r *resolver) resolveGatherChoice(
	ctx context.Context,
	loc, destLabel, destFieldName string,
	dstType types.Type,
	poolTypeNames []string,
	cands []gatherCandidate,
	claimed map[string]bool,
	detOnly bool,
	caseInsensitiveExact bool,
	extraTargetDoc string,
	stateOverride string,
) (*gatherCandidate, error) {
	srcSummary := strings.Join(poolTypeNames, ", ")

	// 1. Exact name match (direct field / whole-value label, or unique nested exact leaf name).
	if destFieldName != "" {
		if path, ok := uniqueExactMatchPath(cands, destFieldName, caseInsensitiveExact); ok {
			for i := range cands {
				if cands[i].path == path {
					if claimed != nil {
						claimed[cands[i].path] = true
					}
					r.traces = append(r.traces, Trace{
						Location: loc, Dest: destLabel, SrcType: srcSummary,
						Selected: cands[i].path, Method: "deterministic",
					})
					return &cands[i], nil
				}
			}
		}
	}

	// 2. Sibling claimed-path elimination.
	working := cands
	if len(claimed) > 0 && len(working) > 1 {
		var unclaimed []gatherCandidate
		for _, c := range working {
			if !claimed[c.path] {
				unclaimed = append(unclaimed, c)
			}
		}
		if len(unclaimed) > 0 {
			working = unclaimed
		}
	}

	// 3. For named semantic types, prefer a unique shallow candidate (depth 0 or 1).
	if isNamedSemanticType(dstType) && len(working) > 1 {
		var shallow []gatherCandidate
		for _, c := range working {
			if c.depth <= 1 {
				shallow = append(shallow, c)
			}
		}
		if len(shallow) == 1 {
			working = shallow
		}
	}

	// 4. Unique remaining candidate -> Tier 0 deterministic.
	if len(working) == 1 {
		if claimed != nil {
			claimed[working[0].path] = true
		}
		r.traces = append(r.traces, Trace{
			Location: loc, Dest: destLabel, SrcType: srcSummary,
			Selected: working[0].path, Method: "deterministic",
		})
		return &working[0], nil
	}

	// 5. Multiple compatible candidates: gather real codebase evidence, check lockfile,
	// fail closed on zero evidence, then run symmetric fwd+rev COBA Choice.
	lockKey := fmt.Sprintf("%s (%s) <- gather(%s)", destLabel, r.ts(dstType), srcSummary)
	byPath := make(map[string]leafCandidate, len(working))
	candByPath := make(map[string]*gatherCandidate, len(working))
	candNames := make([]string, len(working))
	fwdOpts := make([]decision.Option, len(working))
	lspDocs := make(map[string]string)
	leaves := make([]leafCandidate, len(working))
	hasEvidence := false

	for i := range working {
		c := &working[i]
		lf := leafCandidate{
			path:        c.path,
			ownerStruct: c.ownerStruct,
			leafField:   c.leafField,
			depth:       c.depth,
			plan:        c.plan,
		}
		leaves[i] = lf
		byPath[c.path] = lf
		candByPath[c.path] = c
		candNames[i] = c.path

		tag := "none"
		written := "unknown"
		used := "unknown"
		doc := "none"

		if c.doc != "" {
			doc = c.doc
			lspDocs[c.root.label] = c.doc
			hasEvidence = true
		}
		if r.codeCtx != nil && c.ownerStruct != "" && c.leafField != "" {
			if t := r.codeCtx.FieldTag(c.ownerStruct, c.leafField); t != "" {
				tag = t
				hasEvidence = true
			}
			if w, u := r.codeCtx.FieldEvidence(ctx, c.ownerStruct, c.leafField); w != "" || u != "" {
				if w != "" {
					written = w
					hasEvidence = true
				}
				if u != "" {
					used = u
					hasEvidence = true
				}
			}
			if d := r.codeCtx.FieldDoc(ctx, c.ownerStruct, c.leafField); d != "" {
				if c.doc != "" {
					doc = d + " (" + c.doc + ")"
				} else {
					doc = d
				}
				lspDocs[c.ownerStruct+"."+c.leafField] = d
				hasEvidence = true
			}
		}

		sourceDesc := c.root.label
		if c.depth == 0 {
			sourceDesc = c.root.label + " return value"
		}
		desc := fmt.Sprintf("source: %s | tag: %s | written: %s | used: %s | doc: %s", sourceDesc, tag, written, used, doc)
		fwdOpts[i] = decision.Option{Label: c.path, Description: desc}
	}

	var claimedList []string
	for k := range claimed {
		claimedList = append(claimedList, k)
	}
	slices.Sort(claimedList)

	if r.lockfile != nil {
		if locked, ok := r.lockfile.Entries[lockKey]; ok {
			if c, valid := candByPath[locked]; valid {
				if claimed != nil {
					claimed[c.path] = true
				}
				r.traces = append(r.traces, Trace{
					Location: loc, Dest: destLabel, SrcType: srcSummary,
					Selected: c.path, Method: "lockfile", Candidates: candNames,
					LSPDocs: lspDocs, Claimed: claimedList,
				})
				return c, nil
			}
			return nil, fmt.Errorf("%s: gollm: stale gollm.lock entry %q -> %q is no longer a valid candidate", loc, lockKey, locked)
		}
	}

	if r.frozen {
		if detOnly {
			return nil, fmt.Errorf("%s: gollm: deferred deterministic pass", loc)
		}
		return nil, fmt.Errorf("%s: gollm: missing gollm.lock entry for %q (frozen mode forbids model calls)", loc, lockKey)
	}
	if detOnly {
		return nil, fmt.Errorf("%s: gollm: needs model resolution for %s", loc, destLabel)
	}
	if r.codeCtx != nil && !hasEvidence {
		r.traces = append(r.traces, Trace{
			Location: loc, Dest: destLabel, SrcType: srcSummary,
			Method: "rejected", Candidates: candNames,
			LSPDocs: lspDocs, Claimed: claimedList,
			Options: fwdOpts,
		})
		return nil, fmt.Errorf(
			"%s: gollm: no evidence for %s (%s) from {%s} (candidates: %s)\n  gollm does not match by field names alone without struct tags, write/call refs, or doc comments\n  fix: add doc comments, struct tags, semantic types, or explicit Dst{...} overrides",
			loc, destLabel, r.ts(dstType), srcSummary, strings.Join(candNames, ", "),
		)
	}

	revOpts := slices.Clone(fwdOpts)
	slices.Reverse(revOpts)

	targetPhrase := humanizeTarget(destLabel)
	targetDoc := extraTargetDoc
	dstStructName := ""
	if dot := strings.LastIndexByte(destLabel, '.'); dot > 0 {
		dstStructName = destLabel[:dot]
		if r.codeCtx != nil && destFieldName != "" && targetDoc == "" {
			targetDoc = r.codeCtx.FieldDoc(ctx, dstStructName, destFieldName)
			if targetDoc != "" {
				lspDocs[dstStructName+"."+destFieldName] = targetDoc
			}
		}
		if idx := strings.LastIndexByte(dstStructName, '.'); idx >= 0 {
			dstStructName = dstStructName[idx+1:]
		}
	}
	state := stateOverride
	if state == "" {
		state = fmt.Sprintf("Hydrating %s from gathered results {%s}. Target field: %s.", dstStructName, srcSummary, targetPhrase)
	}
	if targetDoc != "" {
		state = state + " [" + targetDoc + "]"
	}
	instr := fmt.Sprintf("Which candidate provides %s?", targetPhrase)

	// Choose real source type/name for clean diagnostics and alt-view formatting
	// when all remaining candidates share a single source root/struct.
	choiceSrcType := types.Type(types.NewTuple())
	srcStructName := "gather"
	sharedRootType := working[0].root.ownerType
	allSameRoot := true
	for _, c := range working[1:] {
		if c.root.resIdx != working[0].root.resIdx {
			allSameRoot = false
			break
		}
	}
	if allSameRoot && sharedRootType != nil {
		choiceSrcType = sharedRootType
		srcStructName = shortTypeName(r.ts(sharedRootType))
	}

	plan, err := r.finishLeafChoice(
		ctx, loc, destLabel, choiceSrcType, dstType, lockKey,
		byPath, candNames, fwdOpts, revOpts, claimed, claimedList, lspDocs,
		srcStructName, dstStructName, targetPhrase, targetDoc, state, instr, leaves,
	)
	if err != nil {
		return nil, err
	}
	for i := range working {
		if working[i].plan == plan {
			return &working[i], nil
		}
	}
	// Fallback match via trace selection.
	if len(r.traces) > 0 {
		sel := r.traces[len(r.traces)-1].Selected
		if c, ok := candByPath[sel]; ok {
			return c, nil
		}
	}
	return nil, fmt.Errorf("%s: gollm: internal error matching selected gather plan for %s", loc, destLabel)
}

func uniqueExactMatchPath(cands []gatherCandidate, targetName string, caseInsensitive bool) (string, bool) {
	if targetName == "" {
		return "", false
	}
	// 1. Exact case-sensitive match on direct field (depth == 1) or whole-value label (depth == 0).
	var exactDirect []string
	for _, c := range cands {
		if c.depth == 1 && c.leafField == targetName {
			exactDirect = append(exactDirect, c.path)
		} else if c.depth == 0 && c.path == targetName {
			exactDirect = append(exactDirect, c.path)
		}
	}
	if len(exactDirect) == 1 {
		return exactDirect[0], true
	}
	if len(exactDirect) > 1 {
		return "", false
	}

	// 2. Optional case-insensitive direct match (for Stage A fetcher params like userID -> UserID).
	if caseInsensitive {
		var ciDirect []string
		for _, c := range cands {
			if c.depth == 1 && strings.EqualFold(c.leafField, targetName) {
				ciDirect = append(ciDirect, c.path)
			} else if c.depth == 0 && strings.EqualFold(c.path, targetName) {
				ciDirect = append(ciDirect, c.path)
			}
		}
		if len(ciDirect) == 1 {
			return ciDirect[0], true
		}
		if len(ciDirect) > 1 {
			return "", false
		}
	}

	// 3. Unique nested exact leaf-name match only when no direct (depth <= 1) candidates exist.
	hasShallow := false
	var exactNested []string
	for _, c := range cands {
		if c.depth <= 1 {
			hasShallow = true
		}
		if c.depth > 1 && (c.leafField == targetName || (caseInsensitive && strings.EqualFold(c.leafField, targetName))) {
			exactNested = append(exactNested, c.path)
		}
	}
	if !hasShallow && len(exactNested) == 1 {
		return exactNested[0], true
	}
	return "", false
}

func planDerefsRoot(plan *planNode) bool {
	if plan == nil {
		return false
	}
	return plan.kind == planDeref || plan.kind == planSelect
}

func isPointerType(t types.Type) bool {
	if t == nil {
		return false
	}
	_, ok := t.Underlying().(*types.Pointer)
	return ok
}

func isSimpleCallableExpr(expr ast.Expr) bool {
	switch x := expr.(type) {
	case *ast.Ident:
		return true
	case *ast.SelectorExpr:
		return isSimpleCallableExpr(x.X)
	}
	return false
}

func describeFetcherExpr(expr ast.Expr, idx int) string {
	switch x := expr.(type) {
	case *ast.Ident:
		if x.Name != "" {
			return x.Name
		}
	case *ast.SelectorExpr:
		base := describeFetcherExpr(x.X, idx)
		if base != "" && x.Sel != nil {
			return base + "." + x.Sel.Name
		}
		if x.Sel != nil {
			return x.Sel.Name
		}
	}
	return fmt.Sprintf("fetcher%d", idx)
}

func describeSrcExpr(expr ast.Expr) string {
	switch x := expr.(type) {
	case *ast.Ident:
		if x.Name != "" {
			return x.Name
		}
	case *ast.SelectorExpr:
		if x.Sel != nil {
			return x.Sel.Name
		}
	}
	return "src"
}

func (e *emitter) lookupFetcherDoc(expr ast.Expr) string {
	if e.res == nil || e.res.codeCtx == nil {
		return ""
	}
	name := ""
	recvName := ""
	switch x := expr.(type) {
	case *ast.Ident:
		name = x.Name
	case *ast.SelectorExpr:
		name = x.Sel.Name
		if obj := e.info.ObjectOf(x.Sel); obj != nil {
			if sig, ok := obj.Type().(*types.Signature); ok && sig.Recv() != nil {
				rt := sig.Recv().Type()
				if ptr, ok := rt.(*types.Pointer); ok {
					rt = ptr.Elem()
				}
				if named, ok := rt.(*types.Named); ok {
					recvName = named.Obj().Name()
				}
			}
		}
	}
	if name == "" {
		return ""
	}
	for _, decl := range e.file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Name.Name != name {
				continue
			}
			if recvName == "" && d.Recv == nil {
				return cleanDocComment(d.Doc, nil)
			}
			if recvName != "" && d.Recv != nil && len(d.Recv.List) > 0 {
				if baseTypeName(d.Recv.List[0].Type) == recvName {
					return cleanDocComment(d.Doc, nil)
				}
			}
		case *ast.GenDecl:
			if d.Tok != token.VAR {
				continue
			}
			for _, sp := range d.Specs {
				vs, ok := sp.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, id := range vs.Names {
					if id.Name == name {
						doc := cleanDocComment(vs.Doc, vs.Comment)
						if doc == "" && len(d.Specs) == 1 {
							doc = cleanDocComment(d.Doc, nil)
						}
						return doc
					}
				}
			}
		}
	}
	// Interface method doc comment (e.g. svc.FetchProfile where svc is an interface).
	if recvName != "" {
		for _, decl := range e.file.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, sp := range gd.Specs {
				ts, ok := sp.(*ast.TypeSpec)
				if !ok || ts.Name.Name != recvName {
					continue
				}
				it, ok := ts.Type.(*ast.InterfaceType)
				if !ok || it.Methods == nil {
					continue
				}
				for _, m := range it.Methods.List {
					for _, mn := range m.Names {
						if mn.Name == name {
							return cleanDocComment(m.Doc, m.Comment)
						}
					}
				}
			}
		}
	}
	return ""
}

func lookupContextInterface() (*types.Interface, error) {
	pkg, err := decideImporter{}.Import("context")
	if err != nil {
		return nil, fmt.Errorf("import context: %w", err)
	}
	obj := pkg.Scope().Lookup("Context")
	if obj == nil {
		return nil, fmt.Errorf("context.Context not found")
	}
	iface, ok := obj.Type().Underlying().(*types.Interface)
	if !ok {
		return nil, fmt.Errorf("context.Context is not an interface")
	}
	return iface, nil
}

// ensureGatherImport ensures importPath is present in file (checking both
// file.Imports and GenDecl specs so repeated calls never duplicate imports)
// and returns the identifier name under which it is imported.
func ensureGatherImport(file *ast.File, importPath string) string {
	quoted := `"` + importPath + `"`
	defaultName := importPath
	if idx := strings.LastIndexByte(importPath, '/'); idx >= 0 {
		defaultName = importPath[idx+1:]
	}
	for _, d := range file.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.IMPORT {
			continue
		}
		for _, sp := range gd.Specs {
			imp, ok := sp.(*ast.ImportSpec)
			if !ok || imp.Path == nil || imp.Path.Value != quoted {
				continue
			}
			if imp.Name != nil && imp.Name.Name != "_" && imp.Name.Name != "." {
				return imp.Name.Name
			}
			return defaultName
		}
	}
	spec := &ast.ImportSpec{Path: &ast.BasicLit{Kind: token.STRING, Value: quoted}}
	for _, d := range file.Decls {
		gd, ok := d.(*ast.GenDecl)
		if ok && gd.Tok == token.IMPORT {
			gd.Specs = append(gd.Specs, spec)
			gd.Lparen = token.Pos(1)
			file.Imports = append(file.Imports, spec)
			return defaultName
		}
	}
	gd := &ast.GenDecl{Tok: token.IMPORT, Specs: []ast.Spec{spec}}
	file.Decls = append([]ast.Decl{gd}, file.Decls...)
	file.Imports = append(file.Imports, spec)
	return defaultName
}

func cloneExpr(expr ast.Expr) ast.Expr {
	if expr == nil {
		return nil
	}
	switch x := expr.(type) {
	case *ast.Ident:
		return ast.NewIdent(x.Name)
	case *ast.SelectorExpr:
		return &ast.SelectorExpr{X: cloneExpr(x.X), Sel: ast.NewIdent(x.Sel.Name)}
	case *ast.IndexExpr:
		return &ast.IndexExpr{X: cloneExpr(x.X), Index: cloneExpr(x.Index)}
	case *ast.StarExpr:
		return &ast.StarExpr{X: cloneExpr(x.X)}
	case *ast.UnaryExpr:
		return &ast.UnaryExpr{Op: x.Op, X: cloneExpr(x.X)}
	case *ast.ParenExpr:
		return &ast.ParenExpr{X: cloneExpr(x.X)}
	case *ast.BasicLit:
		return &ast.BasicLit{Kind: x.Kind, Value: x.Value}
	case *ast.CallExpr:
		args := make([]ast.Expr, len(x.Args))
		for i, a := range x.Args {
			args[i] = cloneExpr(a)
		}
		return &ast.CallExpr{Fun: cloneExpr(x.Fun), Args: args}
	default:
		return stripExprPos(expr)
	}
}
