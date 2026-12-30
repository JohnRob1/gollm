package transpile

import (
	"context"
	"fmt"
	"go/types"
	"os"
	"slices"
	"strings"
	"time"
	"unicode"

	"gollm/decision"
	"gollm/decision/choice"
)

const (
	defaultMinConfidence = decision.Probability(0.70)
	defaultMinMargin     = decision.Probability(0.40)
	defaultMaxDepth      = 6
	defaultModel         = "coba:1b"
	defaultFallbackModel = "coba:1b"
)

// Decider abstracts the compile-time Choice call so unit tests can run offline.
type Decider interface {
	Choice(ctx context.Context, state, instructions string, options ...decision.Option) (decision.ChoiceResult, error)
}

type systemOneDecider struct {
	model      string
	forceModel bool
}

func (d systemOneDecider) Choice(ctx context.Context, state, instructions string, options ...decision.Option) (decision.ChoiceResult, error) {
	if d.model != "" && (d.forceModel || os.Getenv("GOLLM_HTTP_MODEL") == "") {
		prev, had := os.LookupEnv("GOLLM_HTTP_MODEL")
		os.Setenv("GOLLM_HTTP_MODEL", d.model)
		defer func() {
			if had {
				os.Setenv("GOLLM_HTTP_MODEL", prev)
			} else {
				os.Unsetenv("GOLLM_HTTP_MODEL")
			}
		}()
	}
	return choice.Choice(ctx, state, instructions, options...)
}

// Trace records a single compile-time structural decision (including exact model
// inputs, LSP/AST doc context, probability distributions, and timings) for
// diagnostics and the HTML test runner dashboard.
type Trace struct {
	Location     string                       `json:"location"`
	Dest         string                       `json:"dest"`
	SrcType      string                       `json:"src_type"`
	Selected     string                       `json:"selected"`
	Method       string                       `json:"method"` // "deterministic", "lockfile", "model", "deferred", "rejected"
	Model        string                       `json:"model,omitempty"`
	DurationMs   float64                      `json:"duration_ms"`
	LSPDocs      map[string]string            `json:"lsp_docs,omitempty"`
	Claimed      []string                     `json:"claimed,omitempty"`
	State        string                       `json:"state,omitempty"`
	Instructions string                       `json:"instructions,omitempty"`
	Options      []decision.Option            `json:"options,omitempty"`
	FwdSelected  string                       `json:"fwd_selected,omitempty"`
	RevSelected  string                       `json:"rev_selected,omitempty"`
	FwdConf      decision.Probability         `json:"fwd_conf,omitempty"`
	RevConf      decision.Probability         `json:"rev_conf,omitempty"`
	FwdMargin    decision.Probability         `json:"fwd_margin,omitempty"`
	RevMargin    decision.Probability         `json:"rev_margin,omitempty"`
	FwdProbs     []decision.OptionProbability `json:"fwd_probs,omitempty"`
	RevProbs     []decision.OptionProbability `json:"rev_probs,omitempty"`
	Candidates   []string                     `json:"candidates,omitempty"`
}

type planKind int

const (
	planCopy planKind = iota
	planDeref
	planAddr
	planMap
	planIndex
	planRecord
	planSelect
)

type recordFieldPlan struct {
	name string
	plan *planNode
}

type planNode struct {
	kind         planKind
	fieldName    string
	dstType      types.Type
	next         *planNode
	keyPlan      *planNode
	valPlan      *planNode
	recordFields []recordFieldPlan
}

type resolver struct {
	pkg           *types.Package
	decider       Decider
	modelName     string
	lockfile      *Lockfile
	codeCtx       *CodeContext
	frozen        bool
	minConfidence decision.Probability
	minMargin     decision.Probability
	maxDepth      int
	deferOnAmbig  bool
	deferredCount int
	traces        []Trace
}

func (r *resolver) ts(t types.Type) string {
	return typeString(t, r.pkg)
}

// leafCandidate represents a complete, type-verified path from a source struct
// to a leaf field assignable (directly or via *T <-> T) to dstType.
type leafCandidate struct {
	path        string    // e.g. "Customer.Contact.PrimaryEmail"
	ownerStruct string    // struct type name owning the leaf field (e.g. "ContactInfo")
	leafField   string    // leaf field name (e.g. "PrimaryEmail")
	depth       int       // 1 = direct field, 2+ = nested field
	plan        *planNode // ready-to-emit structural plan
}

func (r *resolver) resolve(ctx context.Context, loc, destLabel, destFieldName string, srcType, dstType types.Type, depth int) (*planNode, error) {
	return r.resolveWithClaimed(ctx, loc, destLabel, destFieldName, srcType, dstType, depth, nil, false)
}

func (r *resolver) resolveWithClaimed(ctx context.Context, loc, destLabel, destFieldName string, srcType, dstType types.Type, depth int, claimed map[string]bool, detOnly bool) (*planNode, error) {
	if depth > r.maxDepth {
		return nil, fmt.Errorf("%s: gollm: exceeded max recursion depth (%d) resolving %s from %s", loc, r.maxDepth, destLabel, r.ts(srcType))
	}

	// 1. Direct assignability -> copy (0 model calls).
	if types.AssignableTo(srcType, dstType) {
		return &planNode{kind: planCopy, dstType: dstType}, nil
	}

	// 2. Pointer unwrap (*T -> T) when underlying is assignable or struct.
	if srcPtr, ok := srcType.Underlying().(*types.Pointer); ok {
		if types.AssignableTo(srcPtr.Elem(), dstType) {
			return &planNode{kind: planDeref, dstType: dstType, next: &planNode{kind: planCopy, dstType: dstType}}, nil
		}
		if _, isStruct := srcPtr.Elem().Underlying().(*types.Struct); isStruct {
			sub, err := r.resolve(ctx, loc, destLabel, destFieldName, srcPtr.Elem(), dstType, depth+1)
			if err != nil {
				return nil, err
			}
			return &planNode{kind: planDeref, dstType: srcPtr.Elem(), next: sub}, nil
		}
	}

	// 3. Pointer wrap (T -> *T) when T is assignable to *dstType.
	if dstPtr, ok := dstType.Underlying().(*types.Pointer); ok {
		if types.AssignableTo(srcType, dstPtr.Elem()) {
			return &planNode{kind: planAddr, dstType: dstType, next: &planNode{kind: planCopy, dstType: dstPtr.Elem()}}, nil
		}
	}

	// 4. Slice mapping ([]Dst <- []Src) -> deterministic nil-preserving loop, recurse once on elements.
	if dstSlice, ok := dstType.Underlying().(*types.Slice); ok {
		if srcSlice, ok := srcType.Underlying().(*types.Slice); ok {
			elemPlan, err := r.resolve(ctx, loc, destLabel+"[i]", destFieldName, srcSlice.Elem(), dstSlice.Elem(), depth+1)
			if err != nil {
				return nil, err
			}
			return &planNode{kind: planMap, dstType: dstType, next: elemPlan}, nil
		}
	}

	// 4b. Map indexing (map[K]V <- []SrcElem) -> deterministic nil-preserving loop,
	// projecting the map key from the target name (e.g. UsersByEmail -> "Email")
	// and recursively adapting/copying each value.
	if dstMap, ok := dstType.Underlying().(*types.Map); ok {
		if srcSlice, ok := srcType.Underlying().(*types.Slice); ok {
			keyHint := extractMapKeyHint(destFieldName)
			keyLabel := destLabel
			if keyHint != "" {
				keyLabel = keyHint
			}
			keyPlan, err := r.resolve(ctx, loc, keyLabel, keyHint, srcSlice.Elem(), dstMap.Key(), depth+1)
			if err != nil {
				return nil, err
			}
			valPlan, err := r.resolve(ctx, loc, r.ts(dstMap.Elem()), "", srcSlice.Elem(), dstMap.Elem(), depth+1)
			if err != nil {
				return nil, err
			}
			return &planNode{kind: planIndex, dstType: dstType, keyPlan: keyPlan, valPlan: valPlan}, nil
		}
	}

	// 4c. Struct-to-struct adaptation (DstStruct <- SrcStruct) when not directly assignable
	// and srcType does not already contain a field of dstType:
	if dstStruct, ok := dstType.Underlying().(*types.Struct); ok {
		if _, srcIsStruct := srcType.Underlying().(*types.Struct); srcIsStruct {
			if existing := enumerateLeaves(srcType, dstType, r.maxDepth-depth, 1, r.pkg, map[types.Type]bool{}); len(existing) == 0 {
				fields, err := r.resolveStructFields(ctx, loc, dstType, dstStruct, srcType, nil, depth)
				if err != nil {
					return nil, err
				}
				return &planNode{kind: planRecord, dstType: dstType, recordFields: fields}, nil
			}
		}
	}

	// 5. Struct leaf-path enumeration: go/types deterministically finds all type-compatible
	// leaf paths (handling nested structs and pointers in one shot so small models like
	// coba:1b answers a single plain-English Choice).
	if _, ok := srcType.Underlying().(*types.Struct); !ok {
		return nil, fmt.Errorf("%s: gollm: cannot project %s (%s) from %s", loc, destLabel, r.ts(dstType), r.ts(srcType))
	}

	leaves := enumerateLeaves(srcType, dstType, r.maxDepth-depth, 1, r.pkg, map[types.Type]bool{})
	if len(leaves) == 0 {
		return nil, fmt.Errorf("%s: gollm: no exported field path of %s can reach %s (%s)", loc, r.ts(srcType), destLabel, r.ts(dstType))
	}

	// 5a. Deterministic fast path: exact direct field-name match, or unique nested exact leaf-name match.
	// Empirically validated against coba:1b (8/8 exact-name + compatible-type cases cleared >=0.70 conf
	// and >=0.40 margin with all other evidence empty).
	if destFieldName != "" {
		for _, lf := range leaves {
			if lf.path == destFieldName {
				if claimed != nil {
					claimed[lf.path] = true
				}
				r.traces = append(r.traces, Trace{
					Location: loc, Dest: destLabel, SrcType: r.ts(srcType),
					Selected: lf.path, Method: "deterministic",
				})
				return lf.plan, nil
			}
		}
		var exactLeaves []leafCandidate
		hasDepth1 := false
		for _, lf := range leaves {
			if lf.depth == 1 {
				hasDepth1 = true
			}
			if lf.leafField == destFieldName {
				exactLeaves = append(exactLeaves, lf)
			}
		}
		// Only auto-pick a nested exact leaf-name match when no direct (depth-1)
		// candidates exist; otherwise nested generic names like Target.Name or
		// Author.Name would silently shadow top-level fields like MetricName or Title.
		if len(exactLeaves) == 1 && !hasDepth1 {
			if claimed != nil {
				claimed[exactLeaves[0].path] = true
			}
			r.traces = append(r.traces, Trace{
				Location: loc, Dest: destLabel, SrcType: r.ts(srcType),
				Selected: exactLeaves[0].path, Method: "deterministic",
			})
			return exactLeaves[0].plan, nil
		}
	}

	// 5a-ii. Exclude source paths already claimed by exact-name matches on sibling fields
	// of the same destination struct (e.g. GPGKey.KeyID claimed by APIGPGKey.KeyID).
	if len(claimed) > 0 && len(leaves) > 1 {
		var unclaimed []leafCandidate
		for _, lf := range leaves {
			if !claimed[lf.path] {
				unclaimed = append(unclaimed, lf)
			}
		}
		if len(unclaimed) > 0 {
			leaves = unclaimed
		}
	}

	// 5a-iii. For custom named semantic types (e.g. CommitID, not plain string/int/bool),
	// prefer a unique direct (depth 1) field over deeper nested fields of the same type.
	if isNamedSemanticType(dstType) && len(leaves) > 1 {
		var direct []leafCandidate
		for _, lf := range leaves {
			if lf.depth == 1 {
				direct = append(direct, lf)
			}
		}
		if len(direct) == 1 {
			leaves = direct
		}
	}

	// 5b. Deterministic fast path: exactly 1 type-compatible leaf (e.g. semantic types).
	if len(leaves) == 1 {
		if claimed != nil {
			claimed[leaves[0].path] = true
		}
		r.traces = append(r.traces, Trace{
			Location: loc, Dest: destLabel, SrcType: r.ts(srcType),
			Selected: leaves[0].path, Method: "deterministic",
		})
		return leaves[0].plan, nil
	}

	// 5c. Multiple compatible leaves: check gollm.lock first, then plain-English Forward+Reverse Choice.
	lockKey := fmt.Sprintf("%s (%s) <- %s", destLabel, r.ts(dstType), r.ts(srcType))
	byPath := make(map[string]leafCandidate, len(leaves))
	candNames := make([]string, len(leaves))
	fwdOpts := make([]decision.Option, len(leaves))
	lspDocs := make(map[string]string)
	hasEvidence := false
	for i, lf := range leaves {
		byPath[lf.path] = lf
		candNames[i] = lf.path
		tag := "none"
		written := "unknown"
		used := "unknown"
		doc := "none"
		if r.codeCtx != nil {
			if t := r.codeCtx.FieldTag(lf.ownerStruct, lf.leafField); t != "" {
				tag = t
				hasEvidence = true
			}
			if w, u := r.codeCtx.FieldEvidence(ctx, lf.ownerStruct, lf.leafField); w != "" || u != "" {
				if w != "" {
					written = w
					hasEvidence = true
				}
				if u != "" {
					used = u
					hasEvidence = true
				}
			}
			if d := r.codeCtx.FieldDoc(ctx, lf.ownerStruct, lf.leafField); d != "" {
				doc = d
				lspDocs[lf.ownerStruct+"."+lf.leafField] = d
				hasEvidence = true
			}
		}
		desc := fmt.Sprintf("tag: %s | written: %s | used: %s | doc: %s", tag, written, used, doc)
		fwdOpts[i] = decision.Option{Label: lf.path, Description: desc}
	}

	var claimedList []string
	for k := range claimed {
		claimedList = append(claimedList, k)
	}
	slices.Sort(claimedList)

	if r.lockfile != nil {
		if locked, ok := r.lockfile.Entries[lockKey]; ok {
			if lf, valid := byPath[locked]; valid {
				if claimed != nil {
					claimed[lf.path] = true
				}
				r.traces = append(r.traces, Trace{
					Location: loc, Dest: destLabel, SrcType: r.ts(srcType),
					Selected: lf.path, Method: "lockfile", Candidates: candNames,
					LSPDocs: lspDocs, Claimed: claimedList,
				})
				return lf.plan, nil
			}
			return nil, fmt.Errorf("%s: gollm: stale gollm.lock entry %q -> %q is no longer a valid path of %s",
				loc, lockKey, locked, r.ts(srcType))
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
			Location: loc, Dest: destLabel, SrcType: r.ts(srcType),
			Method: "rejected", Candidates: candNames,
			LSPDocs: lspDocs, Claimed: claimedList,
			Options: fwdOpts,
		})
		return nil, fmt.Errorf(
			"%s: gollm: no evidence for %s (%s) from %s (candidates: %s)\n  gollm does not match by field names alone without struct tags, write/call refs, or doc comments\n  fix: add doc comments, struct tags, semantic types, or write the field path explicitly",
			loc, destLabel, r.ts(dstType), r.ts(srcType), strings.Join(candNames, ", "),
		)
	}

	revOpts := slices.Clone(fwdOpts)
	slices.Reverse(revOpts)

	targetPhrase := humanizeTarget(destLabel)
	targetDoc := ""
	if r.codeCtx != nil && destFieldName != "" {
		if dot := strings.LastIndexByte(destLabel, '.'); dot > 0 {
			dstStructName := strings.TrimSuffix(destLabel[:dot], "[i]")
			targetDoc = r.codeCtx.FieldDoc(ctx, dstStructName, destFieldName)
			if targetDoc != "" {
				lspDocs[dstStructName+"."+destFieldName] = targetDoc
			}
		}
	}
	srcStructName := strings.TrimPrefix(r.ts(srcType), "*")
	dstStructName := ""
	if dot := strings.LastIndexByte(destLabel, '.'); dot > 0 {
		dstStructName = strings.TrimSuffix(destLabel[:dot], "[i]")
		if idx := strings.LastIndexByte(dstStructName, '.'); idx >= 0 {
			dstStructName = dstStructName[idx+1:]
		}
	}
	if idx := strings.LastIndexByte(srcStructName, '.'); idx >= 0 {
		srcStructName = srcStructName[idx+1:]
	}
	state := fmt.Sprintf("We need a value for: %s.", targetPhrase)
	if srcStructName != "" && dstStructName != "" && !strings.HasPrefix(dstStructName, "[]") {
		state = fmt.Sprintf("Converting %s to %s. Target field: %s.", srcStructName, dstStructName, targetPhrase)
	}
	if targetDoc != "" {
		state = state + " [" + targetDoc + "]"
	}
	instr := fmt.Sprintf("Which source field maps to %s?", targetPhrase)

	return r.finishLeafChoice(ctx, loc, destLabel, srcType, dstType, lockKey, byPath, candNames, fwdOpts, revOpts, claimed, claimedList, lspDocs, srcStructName, dstStructName, targetPhrase, targetDoc, state, instr, leaves)
}

func (r *resolver) finishLeafChoice(
	ctx context.Context, loc, destLabel string,
	srcType, dstType types.Type, lockKey string,
	byPath map[string]leafCandidate, candNames []string,
	fwdOpts, revOpts []decision.Option,
	claimed map[string]bool, claimedList []string, lspDocs map[string]string,
	srcStructName, dstStructName, targetPhrase, targetDoc, state, instr string,
	leaves []leafCandidate,
) (*planNode, error) {
	runFwdRev := func(st, in string, optsF []decision.Option) (decision.ChoiceResult, decision.ChoiceResult, float64, decision.Probability, decision.Probability, decision.Probability, decision.Probability, error) {
		optsR := slices.Clone(optsF)
		slices.Reverse(optsR)
		tCall := time.Now()
		rF, err := r.decider.Choice(ctx, st, in, optsF...)
		if err != nil {
			return decision.ChoiceResult{}, decision.ChoiceResult{}, 0, 0, 0, 0, 0, fmt.Errorf("%s: gollm: model call failed for %s: %w", loc, destLabel, err)
		}
		rR, err := r.decider.Choice(ctx, st, in, optsR...)
		if err != nil {
			return decision.ChoiceResult{}, decision.ChoiceResult{}, 0, 0, 0, 0, 0, fmt.Errorf("%s: gollm: reverse model call failed for %s: %w", loc, destLabel, err)
		}
		ms := float64(time.Since(tCall).Microseconds()) / 1000.0
		fm := top2Margin(rF)
		rm := top2Margin(rR)
		return rF, rR, ms, fm, rm, (rF.Confidence + rR.Confidence) / 2, (fm + rm) / 2, nil
	}

	rFwd, rRev, callMs, fwdMargin, revMargin, avgConf, avgMargin, err := runFwdRev(state, instr, fwdOpts)
	if err != nil {
		return nil, err
	}
	usedState, usedInstr, usedOpts := state, instr, fwdOpts

	passed := rFwd.Selected == rRev.Selected && avgConf >= r.minConfidence && avgMargin >= r.minMargin

	// When the primary view is inconclusive, try compact-evidence and
	// Go-qualified reformulations once before failing closed.
	if !passed && !r.deferOnAmbig && r.modelName != "" && srcStructName != "" {
		type altView struct {
			st     string
			in     string
			optFmt func(o decision.Option) string
		}
		var altViews []altView
		if dstStructName != "" && !strings.HasPrefix(dstStructName, "[]") {
			dstTypeShort := shortTypeName(r.ts(dstType))
			altViews = []altView{
				{
					st:     state,
					in:     instr,
					optFmt: func(o decision.Option) string { return compactEvidenceDesc(o.Description, o.Label) },
				},
				{
					st:     fmt.Sprintf("Go struct conversion: %s -> %s. Need %s.%s.", srcStructName, dstStructName, dstStructName, targetPhrase),
					in:     fmt.Sprintf("Which %s field provides %s?", srcStructName, targetPhrase),
					optFmt: func(o decision.Option) string { return srcStructName + "." + o.Label + ": " + o.Description },
				},
				{
					st:     fmt.Sprintf("We need a value for %s when adapting %s to %s.", targetPhrase, srcStructName, dstStructName),
					in:     fmt.Sprintf("Which %s field is equivalent to %s?", dstTypeShort, targetPhrase),
					optFmt: func(o decision.Option) string { return o.Description + ", field " + o.Label + " of " + srcStructName },
				},
			}
		} else if dstStructName == "" {
			// Map-key indexing fallback: state the indexing task explicitly with compact evidence.
			altViews = []altView{
				{
					st:     fmt.Sprintf("Indexing %s slice into map %s. Choose the field used as the map key.", srcStructName, destLabel),
					in:     fmt.Sprintf("Which %s field is the map key for %s?", srcStructName, destLabel),
					optFmt: func(o decision.Option) string { return compactEvidenceDesc(o.Description, o.Label) },
				},
			}
		}
		for _, v := range altViews {
			stB := v.st
			if targetDoc != "" && !strings.Contains(stB, "["+targetDoc+"]") {
				stB += " [" + targetDoc + "]"
			}
			optsB := make([]decision.Option, len(fwdOpts))
			for i, o := range fwdOpts {
				optsB[i] = decision.Option{
					Label:       o.Label,
					Description: v.optFmt(o),
				}
			}
			rFB, rRB, msB, fmB, rmB, acB, amB, errB := runFwdRev(stB, v.in, optsB)
			if errB == nil && rFB.Selected == rRB.Selected && acB >= r.minConfidence && amB >= r.minMargin {
				rFwd, rRev, callMs = rFB, rRB, callMs+msB
				fwdMargin, revMargin, avgConf, avgMargin = fmB, rmB, acB, amB
				usedState, usedInstr, usedOpts = stB, v.in, optsB
				passed = true
				break
			}
		}
	}

	tr := Trace{
		Location:     loc,
		Dest:         destLabel,
		SrcType:      r.ts(srcType),
		Model:        r.modelName,
		DurationMs:   callMs,
		LSPDocs:      lspDocs,
		Claimed:      claimedList,
		State:        usedState,
		Instructions: usedInstr,
		Options:      usedOpts,
		FwdSelected:  rFwd.Selected,
		RevSelected:  rRev.Selected,
		FwdConf:      rFwd.Confidence,
		RevConf:      rRev.Confidence,
		FwdMargin:    fwdMargin,
		RevMargin:    revMargin,
		FwdProbs:     rFwd.Probabilities,
		RevProbs:     rRev.Probabilities,
		Candidates:   candNames,
	}

	if !passed {
		if r.deferOnAmbig {
			r.deferredCount++
			tr.Method = "deferred"
			r.traces = append(r.traces, tr)
			return leaves[0].plan, nil
		}
		tr.Method = "rejected"
		r.traces = append(r.traces, tr)
		return nil, fmt.Errorf(
			"%s: gollm: ambiguous projection for %s (%s) from %s\n  forward: %s (conf=%.2f, margin=%.2f), reverse: %s (conf=%.2f, margin=%.2f), floors=(conf=%.2f, margin=%.2f)\n  candidates: %s\n  fix: write the field path explicitly or distinguish with semantic types",
			loc, destLabel, r.ts(dstType), r.ts(srcType),
			rFwd.Selected, rFwd.Confidence, fwdMargin,
			rRev.Selected, rRev.Confidence, revMargin,
			r.minConfidence, r.minMargin,
			strings.Join(candNames, ", "),
		)
	}

	chosen, ok := byPath[rFwd.Selected]
	if !ok {
		return nil, fmt.Errorf("%s: gollm: model returned unknown candidate %q", loc, rFwd.Selected)
	}

	if claimed != nil {
		claimed[chosen.path] = true
	}
	if r.lockfile != nil {
		r.lockfile.Entries[lockKey] = chosen.path
	}
	tr.Method = "model"
	tr.Selected = chosen.path
	r.traces = append(r.traces, tr)
	return chosen.plan, nil
}

// compactEvidenceDesc drops empty placeholder slots (tag: none, written: unknown,
// used: unknown, doc: none) while preserving the key prefixes on present evidence.
func compactEvidenceDesc(desc, fallbackLabel string) string {
	var keep []string
	for _, part := range strings.Split(desc, " | ") {
		p := strings.TrimSpace(part)
		switch p {
		case "", "tag: none", "written: unknown", "used: unknown", "doc: none":
			continue
		}
		keep = append(keep, p)
	}
	if len(keep) == 0 {
		return humanizePath(fallbackLabel)
	}
	return strings.Join(keep, " | ")
}

// resolveStructFields resolves all exported, non-overridden fields of dstStruct
// using deterministic-first + declaration-order iterative elimination so sibling
// claimed paths narrow remaining fields deterministically without reordering traps.
func (r *resolver) resolveStructFields(ctx context.Context, loc string, dstType types.Type, dstStruct *types.Struct, srcType types.Type, overridden map[string]bool, depth int) ([]recordFieldPlan, error) {
	var targetFields []*types.Var
	for i := range dstStruct.NumFields() {
		f := dstStruct.Field(i)
		if !f.Exported() || overridden[f.Name()] {
			continue
		}
		targetFields = append(targetFields, f)
	}
	if len(targetFields) == 0 {
		return nil, nil
	}

	claimed := collectExactClaims(dstStruct, srcType, overridden)
	plans := make([]*planNode, len(targetFields))
	resolvedCount := 0

	runDetPass := func() {
		for {
			progressed := false
			for i, f := range targetFields {
				if plans[i] != nil {
					continue
				}
				fieldLabel := r.ts(dstType) + "." + f.Name()
				if fp, err := r.resolveWithClaimed(ctx, loc, fieldLabel, f.Name(), srcType, f.Type(), depth+1, claimed, true); err == nil {
					plans[i] = fp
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
			if plans[i] != nil {
				continue
			}
			fieldLabel := r.ts(dstType) + "." + f.Name()
			fp, err := r.resolveWithClaimed(ctx, loc, fieldLabel, f.Name(), srcType, f.Type(), depth+1, claimed, false)
			if err == nil {
				plans[i] = fp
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

	out := make([]recordFieldPlan, len(targetFields))
	for i, f := range targetFields {
		out[i] = recordFieldPlan{name: f.Name(), plan: plans[i]}
	}
	return out, nil
}

// collectExactClaims returns the set of direct source field names that match
// an exported destination field by exact name and compatible type.
func collectExactClaims(dstStruct *types.Struct, srcType types.Type, overridden map[string]bool) map[string]bool {
	srcStructType := srcType
	if ptr, ok := srcStructType.Underlying().(*types.Pointer); ok {
		srcStructType = ptr.Elem()
	}
	srcStruct, ok := srcStructType.Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	srcByName := make(map[string]types.Type, srcStruct.NumFields())
	for i := range srcStruct.NumFields() {
		sf := srcStruct.Field(i)
		if sf.Exported() {
			srcByName[sf.Name()] = sf.Type()
		}
	}
	claimed := make(map[string]bool)
	for i := range dstStruct.NumFields() {
		df := dstStruct.Field(i)
		if !df.Exported() || overridden[df.Name()] {
			continue
		}
		if st, ok := srcByName[df.Name()]; ok && directAdaptPlan(st, df.Type()) != nil {
			claimed[df.Name()] = true
		}
	}
	return claimed
}

func isNamedSemanticType(t types.Type) bool {
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	_, isNamed := t.(*types.Named)
	return isNamed
}

// enumerateLeaves walks exported struct fields (and pointer-to-struct fields) up to
// maxDepth and collects every type-compatible leaf path to dstType.
func enumerateLeaves(srcType, dstType types.Type, remainingDepth, curDepth int, currentPkg *types.Package, seen map[types.Type]bool) []leafCandidate {
	if remainingDepth <= 0 {
		return nil
	}
	st, ok := srcType.Underlying().(*types.Struct)
	if !ok || seen[srcType] {
		return nil
	}
	seen[srcType] = true
	defer delete(seen, srcType)

	ownerName := typeString(srcType, currentPkg)
	var out []leafCandidate
	for i := range st.NumFields() {
		f := st.Field(i)
		if !f.Exported() {
			continue
		}
		ft := f.Type()
		if leafPlan := directAdaptPlan(ft, dstType); leafPlan != nil {
			out = append(out, leafCandidate{
				path:        f.Name(),
				ownerStruct: ownerName,
				leafField:   f.Name(),
				depth:       curDepth,
				plan:        &planNode{kind: planSelect, fieldName: f.Name(), dstType: ft, next: leafPlan},
			})
			continue
		}

		// Recurse into nested struct or *struct.
		nextStructType := ft
		derefNeeded := false
		if ptr, ok := ft.Underlying().(*types.Pointer); ok {
			if _, isSt := ptr.Elem().Underlying().(*types.Struct); isSt {
				nextStructType = ptr.Elem()
				derefNeeded = true
			}
		}
		if _, isSt := nextStructType.Underlying().(*types.Struct); isSt {
			subLeaves := enumerateLeaves(nextStructType, dstType, remainingDepth-1, curDepth+1, currentPkg, seen)
			for _, sub := range subLeaves {
				child := sub.plan
				if derefNeeded {
					child = &planNode{kind: planDeref, dstType: nextStructType, next: child}
				}
				out = append(out, leafCandidate{
					path:        f.Name() + "." + sub.path,
					ownerStruct: sub.ownerStruct,
					leafField:   sub.leafField,
					depth:       sub.depth,
					plan:        &planNode{kind: planSelect, fieldName: f.Name(), dstType: ft, next: child},
				})
			}
		}
	}
	return out
}

func directAdaptPlan(srcType, dstType types.Type) *planNode {
	if types.AssignableTo(srcType, dstType) {
		return &planNode{kind: planCopy, dstType: dstType}
	}
	if srcPtr, ok := srcType.Underlying().(*types.Pointer); ok && types.AssignableTo(srcPtr.Elem(), dstType) {
		return &planNode{kind: planDeref, dstType: dstType, next: &planNode{kind: planCopy, dstType: dstType}}
	}
	if dstPtr, ok := dstType.Underlying().(*types.Pointer); ok && types.AssignableTo(srcType, dstPtr.Elem()) {
		return &planNode{kind: planAddr, dstType: dstType, next: &planNode{kind: planCopy, dstType: dstPtr.Elem()}}
	}
	return nil
}

// humanizeTarget turns "InvoiceDTO.ContactEmail[i]" into plain English "contact email".
// When the field name itself is very short/generic (e.g. "ID"), it keeps the struct noun ("user id").
func humanizeTarget(destLabel string) string {
	cleaned := strings.ReplaceAll(destLabel, "[i]", "")
	dot := strings.LastIndexByte(cleaned, '.')
	if dot >= 0 && dot+1 < len(cleaned) {
		fieldWords := splitCamelWords(cleaned[dot+1:])
		if len(fieldWords) > 1 || (len(fieldWords) == 1 && len(fieldWords[0]) > 2) {
			return strings.Join(fieldWords, " ")
		}
	}
	words := splitCamelWords(cleaned)
	var kept []string
	for _, w := range words {
		if (w == "dto" || w == "row") && len(words) > 2 {
			continue
		}
		kept = append(kept, w)
	}
	if len(kept) == 0 {
		return strings.Join(words, " ")
	}
	return strings.Join(kept, " ")
}

// humanizePath turns "Customer.Contact.PrimaryEmail" into "customer contact primary email".
func humanizePath(path string) string {
	return strings.Join(splitCamelWords(path), " ")
}

func splitCamelWords(s string) []string {
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == '.' || r == '_' })
	var words []string
	for _, p := range parts {
		runes := []rune(p)
		if len(runes) == 0 {
			continue
		}
		start := 0
		for i := 1; i < len(runes); i++ {
			prev := runes[i-1]
			cur := runes[i]
			nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			// Keep pluralized acronyms intact (e.g. "IDs", "SKUs", "URLs", "SHAs").
			isPluralAcronymTail := unicode.IsUpper(prev) && unicode.IsUpper(cur) &&
				i+1 == len(runes)-1 && runes[i+1] == 's'
			if (unicode.IsLower(prev) && unicode.IsUpper(cur)) ||
				(unicode.IsUpper(prev) && unicode.IsUpper(cur) && nextLower && !isPluralAcronymTail) {
				words = append(words, strings.ToLower(string(runes[start:i])))
				start = i
			}
		}
		words = append(words, strings.ToLower(string(runes[start:])))
	}
	return words
}

// top2Margin returns p_1 - p_2 from Choice probabilities so large structs (k=15, 20)
// cannot mask a 55%/45% coin flip behind normalized confidence against 1/k.
func top2Margin(res decision.ChoiceResult) decision.Probability {
	if len(res.Probabilities) < 2 {
		return res.Confidence
	}
	var p1, p2 decision.Probability
	for _, op := range res.Probabilities {
		if op.Probability > p1 {
			p2 = p1
			p1 = op.Probability
		} else if op.Probability > p2 {
			p2 = op.Probability
		}
	}
	return p1 - p2
}

// extractMapKeyHint extracts the key concept from a map variable/field name
// such as "UsersByEmail" -> "Email" or "ordersByCustomerID" -> "CustomerID".
func extractMapKeyHint(name string) string {
	words := splitCamelWords(name)
	for i := len(words) - 1; i >= 0; i-- {
		if words[i] == "by" && i+1 < len(words) {
			var b strings.Builder
			for _, w := range words[i+1:] {
				if len(w) > 0 {
					b.WriteString(strings.ToUpper(w[:1]) + w[1:])
				}
			}
			return b.String()
		}
	}
	return name
}

func shortTypeName(ts string) string {
	s := strings.TrimPrefix(ts, "*")
	if idx := strings.LastIndexByte(s, '.'); idx >= 0 {
		s = s[idx+1:]
	}
	return s
}

func typeString(t types.Type, currentPkg *types.Package) string {
	return types.TypeString(t, func(p *types.Package) string {
		if p == nil || p == currentPkg {
			return ""
		}
		return p.Name()
	})
}
