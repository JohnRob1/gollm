// Package transpile compiles valid-Go decide markers (`gollm/decide`) into
// plain, zero-overhead, gofmt-formatted *_gollm.go files.
package transpile

import (
	"bytes"
	"context"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"strings"

	"gollm/decision"
)

// Options configures transpilation.
type Options struct {
	Decider         Decider              // Optional; defaults to local System One (coba:1b).
	FallbackDecider Decider              // Optional; overrides FallbackModel for tests.
	Lockfile        *Lockfile            // Optional; read and updated with model resolutions.
	Frozen          bool                 // If true, fail on any missing lockfile entry (0 model calls).
	MinConfidence   decision.Probability // Optional; defaults to 0.70.
	MinMargin       decision.Probability // Optional; top-2 probability margin floor, defaults to 0.40.
	MaxDepth        int                  // Optional; defaults to 6.
	Model           string               // Optional; defaults to coba:1b when GOLLM_HTTP_MODEL is unset.
	FallbackModel   string               // Optional; Tier-2 escalation model (e.g. coba:1b).
	NoFallback      bool                 // If true, disable Tier-2 fallback even when FallbackModel is empty.
	DisableContext  bool                 // If true, disable AST/LSP doc-comment context (for A/B benchmarking).
	UseGopls        bool                 // If true, also query gopls LSP hover for cross-package symbols.
	Tier3Generator  Tier3Generator       // Optional; enables Tier-3 code-gen fallback when Tier 1 & 2 fail closed.
	Tier3Model      string               // Optional; Tier-3 local code-gen model (enables ChatTier3Generator when set).
	Tier3Endpoint   string               // Optional; overrides GOLLM_TIER3_ENDPOINT for ChatTier3Generator.
}

// Result holds the emitted plain Go source and resolution traces.
type Result struct {
	GoSource []byte
	Traces   []Trace
}

// InputFile pairs a Go source filename with its raw source bytes for batched multi-file code generation.
type InputFile struct {
	Filename string
	Source   []byte
}

// Files transpiles a batch of Go files using decide markers in a 3-tier model hierarchy:
//   - Pass 1 runs all files through the decision model (coba:1b) in a single VRAM load.
//   - Pass 2 swaps once to Tier 2 (FallbackModel, default coba:1b) ONLY for files
//     that had deferred fields, reusing Tier 1's resolutions via Lockfile.
//   - Pass 3 (when Tier 3 is enabled) runs Tier 3 code-gen fallback ONLY for
//     files that failed closed in Tier 1/Tier 2.
func Files(ctx context.Context, inputs []InputFile, opts Options) ([]*Result, error) {
	lf := opts.Lockfile
	if lf == nil {
		lf = NewLockfile()
	}
	useFallback := !opts.Frozen && !opts.NoFallback && (opts.FallbackDecider != nil || opts.FallbackModel != "" || opts.Decider == nil)
	fallbackModel := opts.FallbackModel
	if fallbackModel == "" {
		fallbackModel = defaultFallbackModel
	}

	results := make([]*Result, len(inputs))
	var needTier2 []int
	var needTier3 []int
	tier3Diag := make(map[int]error)
	tier3Traces := make(map[int][]Trace)

	// Pass 1: Tier 1 across all files (single model load).
	t1Opts := opts
	t1Opts.Lockfile = lf
	for i, in := range inputs {
		res, deferred, err := transpileFileInternal(ctx, in.Filename, in.Source, t1Opts, useFallback)
		if err != nil {
			if isTier3Eligible(opts, res, err) {
				needTier3 = append(needTier3, i)
				tier3Diag[i] = err
				if res != nil {
					tier3Traces[i] = res.Traces
				}
				continue
			}
			return nil, err
		}
		if deferred > 0 {
			needTier2 = append(needTier2, i)
			continue
		}
		results[i] = res
	}

	// Pass 2: Single model swap to Tier 2 ONLY for files with deferred fields.
	if len(needTier2) > 0 {
		t2Opts := opts
		t2Opts.Lockfile = lf
		t2Opts.Model = fallbackModel
		if opts.FallbackDecider != nil {
			t2Opts.Decider = opts.FallbackDecider
		} else if opts.Decider == nil {
			t2Opts.Decider = systemOneDecider{model: fallbackModel, forceModel: true}
		}
		for _, idx := range needTier2 {
			in := inputs[idx]
			res, _, err := transpileFileInternal(ctx, in.Filename, in.Source, t2Opts, false)
			if err != nil {
				if isTier3Eligible(opts, res, err) {
					needTier3 = append(needTier3, idx)
					tier3Diag[idx] = err
					if res != nil {
						tier3Traces[idx] = res.Traces
					}
					continue
				}
				return nil, err
			}
			results[idx] = res
		}
	}

	// Pass 3: Tier 3 explicit code-gen fallback ONLY for fail-closed files.
	for _, idx := range needTier3 {
		in := inputs[idx]
		res, err := runTier3Fallback(ctx, in.Filename, in.Source, opts, tier3Traces[idx], tier3Diag[idx])
		if err != nil {
			return nil, err
		}
		results[idx] = res
	}
	return results, nil
}

// File transpiles a single Go source file containing gollm/decide markers into
// plain Go and verifies the emitted output with go/types.
func File(ctx context.Context, filename string, src []byte, opts Options) (*Result, error) {
	res, _, err := transpileFileInternal(ctx, filename, src, opts, false)
	if err != nil && isTier3Eligible(opts, res, err) {
		return runTier3Fallback(ctx, filename, src, opts, res.Traces, err)
	}
	return res, err
}

func transpileFileInternal(ctx context.Context, filename string, src []byte, opts Options, deferOnAmbig bool) (*Result, int, error) {
	flipBuildTag := hasGollmBuildTag(src)
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return nil, 0, fmt.Errorf("parse %s: %w", filename, err)
	}

	dfAlias, hasDF := findDecideAlias(file)
	if !hasDF {
		formatted, err := formatFile(fset, file)
		if err != nil {
			return nil, 0, err
		}
		return &Result{GoSource: prependGeneratedHeaderWithTag(formatted, flipBuildTag)}, 0, nil
	}

	// Pass 1: type-check standard Go AST (plus non-tagged sibling package files).
	info := &types.Info{
		Types: make(map[ast.Expr]types.TypeAndValue),
		Defs:  make(map[*ast.Ident]types.Object),
		Uses:  make(map[*ast.Ident]types.Object),
	}
	var realErrs []error
	conf := newTypeConfig(func(e error) {
		realErrs = append(realErrs, e)
	})
	siblings := loadSiblingPackageFiles(fset, filename, file.Name.Name)
	checkFiles := make([]*ast.File, 0, 1+len(siblings))
	checkFiles = append(checkFiles, file)
	checkFiles = append(checkFiles, siblings...)
	pkg, _ := conf.Check(file.Name.Name, fset, checkFiles, info)
	if len(realErrs) > 0 {
		return nil, 0, realErrs[0]
	}

	dec := opts.Decider
	modelName := opts.Model
	if modelName == "" {
		modelName = os.Getenv("GOLLM_HTTP_MODEL")
	}
	if modelName == "" {
		modelName = defaultModel
	}
	if dec == nil {
		dec = systemOneDecider{model: modelName}
	}
	minConf := opts.MinConfidence
	if minConf == 0 {
		minConf = defaultMinConfidence
	}
	minMargin := opts.MinMargin
	if minMargin == 0 {
		minMargin = defaultMinMargin
	}
	maxDepth := opts.MaxDepth
	if maxDepth == 0 {
		maxDepth = defaultMaxDepth
	}
	var codeCtx *CodeContext
	if !opts.DisableContext {
		codeCtx = NewASTContext(fset, file, filename)
		if opts.UseGopls {
			if cl, err := StartGopls(ctx, "."); err == nil && cl != nil {
				codeCtx.lspClient = cl
				if codeCtx.fileURI != "" {
					_ = cl.DidOpen(codeCtx.fileURI, string(src))
				}
				defer codeCtx.Close()
			}
		}
	}

	res := &resolver{
		pkg:           pkg,
		decider:       dec,
		modelName:     modelName,
		lockfile:      opts.Lockfile,
		codeCtx:       codeCtx,
		frozen:        opts.Frozen,
		minConfidence: minConf,
		minMargin:     minMargin,
		maxDepth:      maxDepth,
		deferOnAmbig:  deferOnAmbig,
	}

	// Pass 2 & 3: resolve every decide.* call (From, Slice, Request, Fetch, Wrap, Error).
	if hasDF {
		e := &emitter{
			ctx:         ctx,
			filename:    filename,
			fset:        fset,
			info:        info,
			res:         res,
			decideAlias: dfAlias,
			file:        file,
		}
		if err := e.rewriteFile(file); err != nil {
			return &Result{Traces: res.traces}, 0, err
		}
		if err := rewriteHandleFile(ctx, file, fset, info, dfAlias, filename, res); err != nil {
			return &Result{Traces: res.traces}, 0, err
		}
	}

	if res.deferredCount > 0 {
		return &Result{Traces: res.traces}, res.deferredCount, nil
	}

	stripDecideImportAndDirectives(file)

	formatted, err := formatFile(fset, file)
	if err != nil {
		return nil, 0, fmt.Errorf("format emitted Go: %w", err)
	}
	finalSrc := prependGeneratedHeaderWithTag(formatted, flipBuildTag)

	// Pass 4: strict post-emit go/types verification (0 errors tolerated).
	if err := verifyPlainGo(filename, finalSrc); err != nil {
		return nil, 0, fmt.Errorf("emitted Go failed type-check: %w\n--- emitted ---\n%s", err, finalSrc)
	}

	return &Result{GoSource: finalSrc, Traces: res.traces}, 0, nil
}

type emitter struct {
	ctx         context.Context
	filename    string
	fset        *token.FileSet
	info        *types.Info
	res         *resolver
	decideAlias string
	file        *ast.File
	tmpSeq      int
}

func (e *emitter) nextTmp(prefix string) string {
	e.tmpSeq++
	return fmt.Sprintf("_%s%d", prefix, e.tmpSeq)
}

func (e *emitter) loc(pos token.Pos) string {
	p := e.fset.Position(pos)
	return fmt.Sprintf("%s:%d:%d", e.filename, p.Line, p.Column)
}

func (e *emitter) rewriteFile(file *ast.File) error {
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		if err := e.rewriteBlock(fn.Body); err != nil {
			return err
		}
	}
	return nil
}

func (e *emitter) rewriteBlock(block *ast.BlockStmt) error {
	var newList []ast.Stmt
	for _, stmt := range block.List {
		// Recurse into nested blocks first.
		if err := e.rewriteNestedBlocks(stmt); err != nil {
			return err
		}
		var hoisted []ast.Stmt
		rewritten, err := e.rewriteStmtExprs(stmt, &hoisted)
		if err != nil {
			return err
		}
		newList = append(newList, hoisted...)
		newList = append(newList, rewritten)
	}
	block.List = newList
	return nil
}

func (e *emitter) rewriteNestedBlocks(stmt ast.Stmt) error {
	switch s := stmt.(type) {
	case *ast.BlockStmt:
		return e.rewriteBlock(s)
	case *ast.IfStmt:
		if err := e.rewriteBlock(s.Body); err != nil {
			return err
		}
		if s.Else != nil {
			return e.rewriteNestedBlocks(s.Else)
		}
	case *ast.ForStmt:
		return e.rewriteBlock(s.Body)
	case *ast.RangeStmt:
		return e.rewriteBlock(s.Body)
	case *ast.SwitchStmt:
		return e.rewriteBlock(s.Body)
	case *ast.CaseClause:
		// Rewrite case body inline.
		b := &ast.BlockStmt{List: s.Body}
		if err := e.rewriteBlock(b); err != nil {
			return err
		}
		s.Body = b.List
	}
	return nil
}

func (e *emitter) rewriteStmtExprs(stmt ast.Stmt, hoisted *[]ast.Stmt) (ast.Stmt, error) {
	if out, handled, err := e.rewriteDecideGatherStmt(stmt, hoisted); handled || err != nil {
		return out, err
	}
	if out, handled, err := e.rewriteDecideRequestStmt(stmt, hoisted); handled || err != nil {
		return out, err
	}
	switch s := stmt.(type) {
	case *ast.AssignStmt:
		for i, rhs := range s.Rhs {
			targetName := ""
			if i < len(s.Lhs) {
				if id, ok := s.Lhs[i].(*ast.Ident); ok {
					targetName = id.Name
				}
			}
			ex, err := e.rewriteExprWithTarget(rhs, targetName, hoisted)
			if err != nil {
				return nil, err
			}
			s.Rhs[i] = ex
		}
	case *ast.ReturnStmt:
		for i, res := range s.Results {
			ex, err := e.rewriteExpr(res, hoisted)
			if err != nil {
				return nil, err
			}
			s.Results[i] = ex
		}
	case *ast.ExprStmt:
		ex, err := e.rewriteExpr(s.X, hoisted)
		if err != nil {
			return nil, err
		}
		s.X = ex
	case *ast.DeclStmt:
		if gd, ok := s.Decl.(*ast.GenDecl); ok {
			for _, spec := range gd.Specs {
				if vs, ok := spec.(*ast.ValueSpec); ok {
					for i, val := range vs.Values {
						targetName := ""
						if i < len(vs.Names) {
							targetName = vs.Names[i].Name
						}
						ex, err := e.rewriteExprWithTarget(val, targetName, hoisted)
						if err != nil {
							return nil, err
						}
						vs.Values[i] = ex
					}
				}
			}
		}
	}
	return stmt, nil
}

func (e *emitter) rewriteExpr(expr ast.Expr, hoisted *[]ast.Stmt) (ast.Expr, error) {
	return e.rewriteExprWithTarget(expr, "", hoisted)
}

func (e *emitter) rewriteExprWithTarget(expr ast.Expr, targetName string, hoisted *[]ast.Stmt) (ast.Expr, error) {
	if expr == nil {
		return nil, nil
	}
	switch x := expr.(type) {
	case *ast.CompositeLit:
		return e.rewriteCompositeLit(x, hoisted)
	case *ast.CallExpr:
		if method, ok := matchDecideCall(x, e.decideAlias); ok {
			switch method {
			case "From":
				return e.rewriteDecideFrom(x, targetName, hoisted)
			case "Slice":
				return e.rewriteDecideSlice(x, targetName, hoisted)
			}
		}
		for i, arg := range x.Args {
			ex, err := e.rewriteExpr(arg, hoisted)
			if err != nil {
				return nil, err
			}
			x.Args[i] = ex
		}
		return x, nil
	case *ast.UnaryExpr:
		ex, err := e.rewriteExpr(x.X, hoisted)
		if err != nil {
			return nil, err
		}
		x.X = ex
		return x, nil
	case *ast.ParenExpr:
		ex, err := e.rewriteExpr(x.X, hoisted)
		if err != nil {
			return nil, err
		}
		x.X = ex
		return x, nil
	}
	return expr, nil
}

func (e *emitter) rewriteCompositeLit(lit *ast.CompositeLit, hoisted *[]ast.Stmt) (ast.Expr, error) {
	dstType := e.info.TypeOf(lit)
	var structType *types.Struct
	if dstType != nil {
		structType, _ = dstType.Underlying().(*types.Struct)
	}

	type pendingFieldFrom struct {
		eltIdx    int
		kv        *ast.KeyValueExpr
		fieldName string
		fieldType types.Type
		srcExpr   ast.Expr
		srcType   types.Type
		loc       string
		destLabel string
		plan      *planNode
	}

	// Collect sibling `Field: from src` entries so ones from the same source
	// struct can share claimed-field elimination deterministically.
	var pending []*pendingFieldFrom
	claimedBySrc := make(map[string]map[string]bool)

	for i, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			ex, err := e.rewriteExpr(elt, hoisted)
			if err != nil {
				return nil, err
			}
			lit.Elts[i] = ex
			continue
		}
		if call, ok := kv.Value.(*ast.CallExpr); ok {
			if method, ok := matchDecideCall(call, e.decideAlias); ok && method == "From" && len(call.Args) == 1 {
				if structType == nil {
					return nil, fmt.Errorf("%s: gollm: cannot determine destination struct type for `from`", e.loc(call.Pos()))
				}
				fieldIdent, ok := kv.Key.(*ast.Ident)
				if !ok {
					return nil, fmt.Errorf("%s: gollm: `from` key must be a struct field identifier", e.loc(call.Pos()))
				}
				fieldType := lookupFieldType(structType, fieldIdent.Name)
				if fieldType == nil {
					return nil, fmt.Errorf("%s: gollm: unknown field %s on %s", e.loc(call.Pos()), fieldIdent.Name, e.res.ts(dstType))
				}
				srcExpr := call.Args[0]
				srcType := e.info.TypeOf(srcExpr)
				if srcType == nil {
					return nil, fmt.Errorf("%s: gollm: could not resolve source expression type", e.loc(srcExpr.Pos()))
				}
				srcKey := e.res.ts(srcType)
				if claimedBySrc[srcKey] == nil {
					claimedBySrc[srcKey] = make(map[string]bool)
				}
				// Seed exact-name matches immediately as claimed so ambiguous siblings benefit.
				if _, isStruct := srcType.Underlying().(*types.Struct); isStruct {
					if leaves := enumerateLeaves(srcType, fieldType, 1, 1, e.res.pkg, map[types.Type]bool{}); len(leaves) > 0 {
						for _, lf := range leaves {
							if lf.path == fieldIdent.Name {
								claimedBySrc[srcKey][lf.path] = true
							}
						}
					}
				}
				pending = append(pending, &pendingFieldFrom{
					eltIdx:    i,
					kv:        kv,
					fieldName: fieldIdent.Name,
					fieldType: fieldType,
					srcExpr:   srcExpr,
					srcType:   srcType,
					loc:       e.loc(call.Pos()),
					destLabel: e.res.ts(dstType) + "." + fieldIdent.Name,
				})
				continue
			}
		}
		ex, err := e.rewriteExpr(kv.Value, hoisted)
		if err != nil {
			return nil, err
		}
		kv.Value = ex
	}

	if len(pending) > 0 {
		resolved := 0
		// Phase 1: deterministic/lockfile pass across all `Field: from src` entries first.
		for _, p := range pending {
			claimed := claimedBySrc[e.res.ts(p.srcType)]
			if fp, err := e.res.resolveWithClaimed(e.ctx, p.loc, p.destLabel, p.fieldName, p.srcType, p.fieldType, 0, claimed, true); err == nil {
				p.plan = fp
				resolved++
			}
		}
		// Phase 2: iterative elimination over remaining model-resolved fields.
		for resolved < len(pending) {
			madeProgress := false
			var firstErr error
			for _, p := range pending {
				if p.plan != nil {
					continue
				}
				claimed := claimedBySrc[e.res.ts(p.srcType)]
				fp, err := e.res.resolveWithClaimed(e.ctx, p.loc, p.destLabel, p.fieldName, p.srcType, p.fieldType, 0, claimed, false)
				if err == nil {
					p.plan = fp
					resolved++
					madeProgress = true
				} else if firstErr == nil {
					firstErr = err
				}
			}
			if !madeProgress {
				return nil, firstErr
			}
		}
		for _, p := range pending {
			p.kv.Value = e.emitPlan(p.plan, p.srcExpr, hoisted)
		}
	}
	return lit, nil
}

func (e *emitter) rewriteDecideFrom(call *ast.CallExpr, targetName string, hoisted *[]ast.Stmt) (ast.Expr, error) {
	if len(call.Args) != 1 && len(call.Args) != 2 {
		return nil, fmt.Errorf("%s: decide.From expects 1 or 2 arguments", e.loc(call.Pos()))
	}
	dstType := e.info.TypeOf(call)
	if dstType == nil {
		return nil, fmt.Errorf("%s: decide.From: could not determine target type", e.loc(call.Pos()))
	}
	srcExpr := call.Args[0]
	srcType := e.info.TypeOf(srcExpr)
	if srcType == nil {
		return nil, fmt.Errorf("%s: decide.From: could not determine source type", e.loc(srcExpr.Pos()))
	}
	if len(call.Args) == 2 {
		lit, ok := call.Args[1].(*ast.CompositeLit)
		if !ok {
			return nil, fmt.Errorf("%s: decide.From: override argument must be a struct composite literal", e.loc(call.Args[1].Pos()))
		}
		return e.rewriteAdaptTarget(call.Pos(), dstType, lit, srcExpr, targetName, hoisted)
	}
	if _, isStruct := dstType.Underlying().(*types.Struct); isStruct {
		lit := &ast.CompositeLit{Type: mustParseExpr(e.res.ts(dstType))}
		return e.rewriteAdaptTarget(call.Pos(), dstType, lit, srcExpr, targetName, hoisted)
	}
	return e.resolveNonStructTarget(call.Pos(), dstType, srcType, srcExpr, targetName, hoisted)
}

func (e *emitter) rewriteDecideSlice(call *ast.CallExpr, targetName string, hoisted *[]ast.Stmt) (ast.Expr, error) {
	if len(call.Args) != 1 && len(call.Args) != 2 {
		return nil, fmt.Errorf("%s: decide.Slice expects 1 or 2 arguments", e.loc(call.Pos()))
	}
	dstSliceType := e.info.TypeOf(call)
	if dstSliceType == nil {
		return nil, fmt.Errorf("%s: decide.Slice: could not determine slice type", e.loc(call.Pos()))
	}
	srcExpr := call.Args[0]
	srcType := e.info.TypeOf(srcExpr)
	if srcType == nil {
		return nil, fmt.Errorf("%s: decide.Slice: could not determine source type", e.loc(srcExpr.Pos()))
	}
	if len(call.Args) == 1 {
		return e.resolveNonStructTarget(call.Pos(), dstSliceType, srcType, srcExpr, targetName, hoisted)
	}
	fnLit, ok := call.Args[1].(*ast.FuncLit)
	if !ok || fnLit.Body == nil || len(fnLit.Body.List) == 0 {
		return nil, fmt.Errorf("%s: decide.Slice: override must be a func(item S) T returning a composite literal", e.loc(call.Args[1].Pos()))
	}
	retStmt, ok := fnLit.Body.List[len(fnLit.Body.List)-1].(*ast.ReturnStmt)
	if !ok || len(retStmt.Results) != 1 {
		return nil, fmt.Errorf("%s: decide.Slice: override closure must end with a single return statement", e.loc(fnLit.Pos()))
	}
	overrideLit, ok := retStmt.Results[0].(*ast.CompositeLit)
	if !ok {
		return nil, fmt.Errorf("%s: decide.Slice: override return must be a struct composite literal", e.loc(retStmt.Results[0].Pos()))
	}
	return e.rewriteSliceAdaptParts(call.Pos(), dstSliceType, srcExpr, srcType, overrideLit, formatSliceItemName(fnLit), hoisted)
}

func (e *emitter) resolveNonStructTarget(pos token.Pos, dstType, srcType types.Type, srcExpr ast.Expr, targetName string, hoisted *[]ast.Stmt) (ast.Expr, error) {
	label := targetName
	if label == "" {
		label = e.res.ts(dstType)
	}
	plan, err := e.res.resolve(e.ctx, e.loc(pos), label, targetName, srcType, dstType, 0)
	if err != nil {
		return nil, err
	}
	return e.emitPlan(plan, srcExpr, hoisted), nil
}

func (e *emitter) rewriteAdaptTarget(pos token.Pos, dstType types.Type, lit *ast.CompositeLit, srcExpr ast.Expr, targetName string, hoisted *[]ast.Stmt) (ast.Expr, error) {
	srcType := e.info.TypeOf(srcExpr)
	if srcType == nil {
		return nil, fmt.Errorf("%s: gollm: could not determine adapt source type", e.loc(srcExpr.Pos()))
	}

	// Non-struct container targets (slice `[]Dst from src` or map `map[K]V from src`)
	// delegate directly to the recursive resolver.
	structType, isStruct := dstType.Underlying().(*types.Struct)
	if !isStruct {
		return e.resolveNonStructTarget(pos, dstType, srcType, srcExpr, targetName, hoisted)
	}

	// First rewrite any nested `from` or `decide.*` inside the override block.
	if _, err := e.rewriteCompositeLit(lit, hoisted); err != nil {
		return nil, err
	}

	overridden := make(map[string]bool, len(lit.Elts))
	for _, elt := range lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if id, ok := kv.Key.(*ast.Ident); ok {
				overridden[id.Name] = true
			}
		}
	}

	fields, err := e.res.resolveStructFields(e.ctx, e.loc(pos), dstType, structType, srcType, overridden, 0)
	if err != nil {
		return nil, err
	}
	var generatedElts []ast.Expr
	for _, rf := range fields {
		valExpr := e.emitPlan(rf.plan, srcExpr, hoisted)
		generatedElts = append(generatedElts, &ast.KeyValueExpr{
			Key:   ast.NewIdent(rf.name),
			Value: valExpr,
		})
	}

	// Preserve generated fields first, followed by explicit overrides.
	lit.Elts = append(generatedElts, lit.Elts...)
	return lit, nil
}

func (e *emitter) rewriteSliceAdaptParts(pos token.Pos, dstSliceType types.Type, srcExpr ast.Expr, srcType types.Type, overrideLit *ast.CompositeLit, itemName string, hoisted *[]ast.Stmt) (ast.Expr, error) {
	dstSlice, ok := dstSliceType.Underlying().(*types.Slice)
	if !ok {
		return nil, fmt.Errorf("%s: gollm: target %s is not a slice", e.loc(pos), e.res.ts(dstSliceType))
	}
	dstElemType := dstSlice.Elem()
	dstStruct, ok := dstElemType.Underlying().(*types.Struct)
	if !ok {
		return nil, fmt.Errorf("%s: gollm: slice adapt element %s is not a struct", e.loc(pos), e.res.ts(dstElemType))
	}
	srcSlice, ok := srcType.Underlying().(*types.Slice)
	if !ok {
		return nil, fmt.Errorf("%s: gollm: slice adapt source %s is not a slice", e.loc(pos), e.res.ts(srcType))
	}
	srcElemType := srcSlice.Elem()

	overridden := make(map[string]bool, len(overrideLit.Elts))
	for _, elt := range overrideLit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if id, ok := kv.Key.(*ast.Ident); ok {
				overridden[id.Name] = true
			}
		}
	}

	fields, err := e.res.resolveStructFields(e.ctx, e.loc(pos), dstElemType, dstStruct, srcElemType, overridden, 0)
	if err != nil {
		return nil, err
	}
	outName := e.nextTmp("mapped")
	var bodyHoisted []ast.Stmt
	var elts []ast.Expr
	for _, rf := range fields {
		valExpr := e.emitPlan(rf.plan, ast.NewIdent(itemName), &bodyHoisted)
		elts = append(elts, &ast.KeyValueExpr{
			Key:   ast.NewIdent(rf.name),
			Value: valExpr,
		})
	}
	elts = append(elts, overrideLit.Elts...)

	elemLit := &ast.CompositeLit{
		Type: mustParseExpr(e.res.ts(dstElemType)),
		Elts: elts,
	}
	sliceTypeExpr := mustParseExpr(e.res.ts(dstSliceType))
	varDecl := &ast.DeclStmt{
		Decl: &ast.GenDecl{
			Tok: token.VAR,
			Specs: []ast.Spec{
				&ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent(outName)}, Type: sliceTypeExpr},
			},
		},
	}
	loopBody := append(bodyHoisted, &ast.AssignStmt{
		Lhs: []ast.Expr{&ast.IndexExpr{X: ast.NewIdent(outName), Index: ast.NewIdent("i")}},
		Tok: token.ASSIGN,
		Rhs: []ast.Expr{elemLit},
	})
	ifStmt := &ast.IfStmt{
		Cond: &ast.BinaryExpr{X: srcExpr, Op: token.NEQ, Y: ast.NewIdent("nil")},
		Body: &ast.BlockStmt{
			List: []ast.Stmt{
				&ast.AssignStmt{
					Lhs: []ast.Expr{ast.NewIdent(outName)},
					Tok: token.ASSIGN,
					Rhs: []ast.Expr{
						&ast.CallExpr{
							Fun:  ast.NewIdent("make"),
							Args: []ast.Expr{sliceTypeExpr, &ast.CallExpr{Fun: ast.NewIdent("len"), Args: []ast.Expr{srcExpr}}},
						},
					},
				},
				&ast.RangeStmt{
					Key:   ast.NewIdent("i"),
					Value: ast.NewIdent(itemName),
					Tok:   token.DEFINE,
					X:     srcExpr,
					Body:  &ast.BlockStmt{List: loopBody},
				},
			},
		},
	}
	*hoisted = append(*hoisted, varDecl, ifStmt)
	return ast.NewIdent(outName), nil
}

func (e *emitter) emitPlan(plan *planNode, cur ast.Expr, hoisted *[]ast.Stmt) ast.Expr {
	switch plan.kind {
	case planCopy:
		return cur
	case planDeref:
		deref := &ast.StarExpr{X: cur}
		if plan.next != nil && plan.next.kind != planCopy {
			// In Go, selector `p.Field` automatically dereferences pointer `p`.
			if plan.next.kind == planSelect {
				return e.emitPlan(plan.next, cur, hoisted)
			}
			return e.emitPlan(plan.next, deref, hoisted)
		}
		return deref
	case planAddr:
		tmp := e.nextTmp("ptr")
		*hoisted = append(*hoisted, &ast.AssignStmt{
			Lhs: []ast.Expr{ast.NewIdent(tmp)},
			Tok: token.DEFINE,
			Rhs: []ast.Expr{cur},
		})
		return &ast.UnaryExpr{Op: token.AND, X: ast.NewIdent(tmp)}
	case planSelect:
		sel := &ast.SelectorExpr{X: cur, Sel: ast.NewIdent(plan.fieldName)}
		return e.emitPlan(plan.next, sel, hoisted)
	case planRecord:
		var elts []ast.Expr
		for _, rf := range plan.recordFields {
			valExpr := e.emitPlan(rf.plan, cur, hoisted)
			elts = append(elts, &ast.KeyValueExpr{
				Key:   ast.NewIdent(rf.name),
				Value: valExpr,
			})
		}
		return &ast.CompositeLit{
			Type: mustParseExpr(e.res.ts(plan.dstType)),
			Elts: elts,
		}
	case planIndex:
		outName := e.nextTmp("idx")
		itemName := "item"
		var bodyHoisted []ast.Stmt
		keyExpr := e.emitPlan(plan.keyPlan, ast.NewIdent(itemName), &bodyHoisted)
		valExpr := e.emitPlan(plan.valPlan, ast.NewIdent(itemName), &bodyHoisted)

		mapTypeExpr := mustParseExpr(e.res.ts(plan.dstType))
		varDecl := &ast.DeclStmt{
			Decl: &ast.GenDecl{
				Tok: token.VAR,
				Specs: []ast.Spec{
					&ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent(outName)}, Type: mapTypeExpr},
				},
			},
		}
		loopBody := append(bodyHoisted, &ast.AssignStmt{
			Lhs: []ast.Expr{&ast.IndexExpr{X: ast.NewIdent(outName), Index: keyExpr}},
			Tok: token.ASSIGN,
			Rhs: []ast.Expr{valExpr},
		})
		ifStmt := &ast.IfStmt{
			Cond: &ast.BinaryExpr{X: cur, Op: token.NEQ, Y: ast.NewIdent("nil")},
			Body: &ast.BlockStmt{
				List: []ast.Stmt{
					&ast.AssignStmt{
						Lhs: []ast.Expr{ast.NewIdent(outName)},
						Tok: token.ASSIGN,
						Rhs: []ast.Expr{
							&ast.CallExpr{
								Fun:  ast.NewIdent("make"),
								Args: []ast.Expr{mapTypeExpr, &ast.CallExpr{Fun: ast.NewIdent("len"), Args: []ast.Expr{cur}}},
							},
						},
					},
					&ast.RangeStmt{
						Key:   ast.NewIdent("_"),
						Value: ast.NewIdent(itemName),
						Tok:   token.DEFINE,
						X:     cur,
						Body:  &ast.BlockStmt{List: loopBody},
					},
				},
			},
		}
		*hoisted = append(*hoisted, varDecl, ifStmt)
		return ast.NewIdent(outName)
	case planMap:
		outName := e.nextTmp("mapped")
		idxName := "i"
		itemName := "item"
		var bodyHoisted []ast.Stmt
		elemExpr := e.emitPlan(plan.next, ast.NewIdent(itemName), &bodyHoisted)

		sliceTypeExpr := mustParseExpr(e.res.ts(plan.dstType))
		varDecl := &ast.DeclStmt{
			Decl: &ast.GenDecl{
				Tok: token.VAR,
				Specs: []ast.Spec{
					&ast.ValueSpec{
						Names: []*ast.Ident{ast.NewIdent(outName)},
						Type:  sliceTypeExpr,
					},
				},
			},
		}

		loopBody := append(bodyHoisted, &ast.AssignStmt{
			Lhs: []ast.Expr{&ast.IndexExpr{X: ast.NewIdent(outName), Index: ast.NewIdent(idxName)}},
			Tok: token.ASSIGN,
			Rhs: []ast.Expr{elemExpr},
		})

		ifStmt := &ast.IfStmt{
			Cond: &ast.BinaryExpr{X: cur, Op: token.NEQ, Y: ast.NewIdent("nil")},
			Body: &ast.BlockStmt{
				List: []ast.Stmt{
					&ast.AssignStmt{
						Lhs: []ast.Expr{ast.NewIdent(outName)},
						Tok: token.ASSIGN,
						Rhs: []ast.Expr{
							&ast.CallExpr{
								Fun: ast.NewIdent("make"),
								Args: []ast.Expr{
									sliceTypeExpr,
									&ast.CallExpr{Fun: ast.NewIdent("len"), Args: []ast.Expr{cur}},
								},
							},
						},
					},
					&ast.RangeStmt{
						Key:   ast.NewIdent(idxName),
						Value: ast.NewIdent(itemName),
						Tok:   token.DEFINE,
						X:     cur,
						Body:  &ast.BlockStmt{List: loopBody},
					},
				},
			},
		}

		*hoisted = append(*hoisted, varDecl, ifStmt)
		return ast.NewIdent(outName)
	}
	return cur
}

func lookupFieldType(st *types.Struct, name string) types.Type {
	for i := range st.NumFields() {
		f := st.Field(i)
		if f.Name() == name {
			return f.Type()
		}
	}
	return nil
}

func formatFile(fset *token.FileSet, file *ast.File) ([]byte, error) {
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, file); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func prependGeneratedHeader(src []byte) []byte {
	const header = "// Code generated by gollm; DO NOT EDIT.\n\n"
	if strings.HasPrefix(string(src), "// Code generated by gollm") {
		return src
	}
	return append([]byte(header), src...)
}

func verifyPlainGo(filename string, src []byte) error {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return err
	}
	siblings := loadSiblingPackageFiles(fset, filename, file.Name.Name)
	checkFiles := make([]*ast.File, 0, 1+len(siblings))
	checkFiles = append(checkFiles, file)
	checkFiles = append(checkFiles, siblings...)
	conf := newTypeConfig(nil)
	_, err = conf.Check(file.Name.Name, fset, checkFiles, nil)
	return err
}

func mustParseExpr(s string) ast.Expr {
	ex, err := parser.ParseExpr(s)
	if err != nil {
		return ast.NewIdent(s)
	}
	return ex
}
