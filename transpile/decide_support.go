package transpile

import (
	"bytes"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const decideImportPath = "gollm/decide"

const decideStubSrc = `package decide

import (
	"context"
	"net/http"
)

type Rule[T any] struct {
	Target error
	Value  T
}

func From[T any, S any](src S, overrides ...T) T { var z T; return z }
func Slice[T any, S any](src []S, overrides ...func(item S) T) []T { return nil }
func Request[Req any](r *http.Request, route string, overrides ...Req) (Req, error) { var z Req; return z, nil }
func Fetch[Dst any, Src any](ctx context.Context, src Src, fetchersAndOverrides ...any) (Dst, error) { var z Dst; return z, nil }
func Wrap(errPtr *error) {}
func Error[T any](err error, rules ...Rule[T]) T { var z T; return z }
func When[T any](target error, value T) Rule[T] { return Rule[T]{Target: target, Value: value} }
`

var (
	stdImpOnce sync.Once
	stdImpInst *cachedStdImporter

	decidePkgOnce sync.Once
	decidePkgInst *types.Package
	decidePkgErr  error
)

type cachedStdImporter struct {
	mu   sync.Mutex
	base types.Importer
	pkgs map[string]*types.Package
}

func getSharedStdImporter() *cachedStdImporter {
	stdImpOnce.Do(func() {
		stdImpInst = &cachedStdImporter{
			base: importer.Default(),
			pkgs: make(map[string]*types.Package),
		}
	})
	return stdImpInst
}

func (c *cachedStdImporter) Import(path string) (*types.Package, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if pkg, ok := c.pkgs[path]; ok {
		return pkg, nil
	}
	pkg, err := c.base.Import(path)
	if err == nil && pkg != nil {
		c.pkgs[path] = pkg
	}
	return pkg, err
}

func (c *cachedStdImporter) ImportFrom(path, dir string, mode types.ImportMode) (*types.Package, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if dir == "" {
		if pkg, ok := c.pkgs[path]; ok {
			return pkg, nil
		}
	}
	var (
		pkg *types.Package
		err error
	)
	if from, ok := c.base.(types.ImporterFrom); ok {
		pkg, err = from.ImportFrom(path, dir, mode)
	} else {
		pkg, err = c.base.Import(path)
	}
	if err == nil && pkg != nil && dir == "" {
		c.pkgs[path] = pkg
	}
	return pkg, err
}

func getDecidePkg() (*types.Package, error) {
	decidePkgOnce.Do(func() {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "decide.go", decideStubSrc, 0)
		if err != nil {
			decidePkgErr = err
			return
		}
		conf := types.Config{Importer: getSharedStdImporter()}
		decidePkgInst, decidePkgErr = conf.Check(decideImportPath, fset, []*ast.File{f}, nil)
	})
	return decidePkgInst, decidePkgErr
}

type decideImporter struct {
	base types.Importer
}

func (d decideImporter) Import(path string) (*types.Package, error) {
	if path == decideImportPath {
		return getDecidePkg()
	}
	if d.base == nil {
		return getSharedStdImporter().Import(path)
	}
	return d.base.Import(path)
}

func (d decideImporter) ImportFrom(path, dir string, mode types.ImportMode) (*types.Package, error) {
	if path == decideImportPath {
		return getDecidePkg()
	}
	if from, ok := d.base.(types.ImporterFrom); ok {
		return from.ImportFrom(path, dir, mode)
	}
	return d.Import(path)
}

func newTypeConfig(errFn func(error)) types.Config {
	return types.Config{
		Importer: decideImporter{base: getSharedStdImporter()},
		Error:    errFn,
	}
}

func importsDecideSource(src []byte) bool {
	return bytes.Contains(src, []byte(`"gollm/decide"`))
}

func findDecideAlias(file *ast.File) (string, bool) {
	for _, imp := range file.Imports {
		if imp.Path != nil && imp.Path.Value == `"`+decideImportPath+`"` {
			if imp.Name != nil {
				if imp.Name.Name == "_" || imp.Name.Name == "." {
					return "", false
				}
				return imp.Name.Name, true
			}
			return "decide", true
		}
	}
	return "", false
}

// matchDecideCall returns the method name if call invokes <alias>.<Method>[...](...)
// for any marker exported by gollm/decide.
func matchDecideCall(call *ast.CallExpr, alias string) (string, bool) {
	if alias == "" || call == nil {
		return "", false
	}
	fun := call.Fun
	switch idx := fun.(type) {
	case *ast.IndexExpr:
		fun = idx.X
	case *ast.IndexListExpr:
		fun = idx.X
	}
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	recv, ok := sel.X.(*ast.Ident)
	if !ok || recv.Name != alias {
		return "", false
	}
	switch sel.Sel.Name {
	case "From", "Slice", "Request", "Fetch", "Wrap", "Error", "When":
		return sel.Sel.Name, true
	}
	return "", false
}

func hasGollmBuildTag(src []byte) bool {
	for _, line := range bytes.Split(src, []byte("\n")) {
		trimmed := strings.TrimSpace(string(line))
		if strings.HasPrefix(trimmed, "package ") {
			break
		}
		if trimmed == "//go:build gollm" || trimmed == "// +build gollm" {
			return true
		}
	}
	return false
}

func stripDecideImportAndDirectives(file *ast.File) {
	keptDecls := make([]ast.Decl, 0, len(file.Decls))
	for _, d := range file.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.IMPORT {
			keptDecls = append(keptDecls, d)
			continue
		}
		keptSpecs := make([]ast.Spec, 0, len(gd.Specs))
		for _, sp := range gd.Specs {
			imp, ok := sp.(*ast.ImportSpec)
			if ok && imp.Path != nil && imp.Path.Value == `"`+decideImportPath+`"` {
				continue
			}
			keptSpecs = append(keptSpecs, sp)
		}
		if len(keptSpecs) > 0 {
			gd.Specs = keptSpecs
			keptDecls = append(keptDecls, gd)
		}
	}
	file.Decls = keptDecls

	keptImports := make([]*ast.ImportSpec, 0, len(file.Imports))
	for _, imp := range file.Imports {
		if imp.Path != nil && imp.Path.Value == `"`+decideImportPath+`"` {
			continue
		}
		keptImports = append(keptImports, imp)
	}
	file.Imports = keptImports

	keptGroups := make([]*ast.CommentGroup, 0, len(file.Comments))
	for _, cg := range file.Comments {
		keptLines := make([]*ast.Comment, 0, len(cg.List))
		for _, c := range cg.List {
			txt := strings.TrimSpace(c.Text)
			if txt == "//go:build gollm" || txt == "// +build gollm" || strings.HasPrefix(txt, "//go:generate ") {
				continue
			}
			keptLines = append(keptLines, c)
		}
		if len(keptLines) > 0 {
			cg.List = keptLines
			keptGroups = append(keptGroups, cg)
		}
	}
	file.Comments = keptGroups
}

func prependGeneratedHeaderWithTag(src []byte, flipBuildTag bool) []byte {
	header := "// Code generated by gollm; DO NOT EDIT.\n\n"
	if flipBuildTag {
		header = "// Code generated by gollm; DO NOT EDIT.\n\n//go:build !gollm\n\n"
	}
	if strings.HasPrefix(string(src), "// Code generated by gollm") {
		return src
	}
	return append([]byte(header), src...)
}

// loadSiblingPackageFiles parses non-generated, non-gollm-tagged .go files in
// the same package directory so multi-file Go packages resolve shared types.
func loadSiblingPackageFiles(fset *token.FileSet, filename, pkgName string) []*ast.File {
	if _, err := os.Stat(filename); err != nil {
		return nil
	}
	dir := filepath.Dir(filename)
	base := filepath.Base(filename)
	wantTests := strings.HasSuffix(base, "_test.go")

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []*ast.File
	for _, ent := range entries {
		name := ent.Name()
		if ent.IsDir() || !strings.HasSuffix(name, ".go") || name == base {
			continue
		}
		if strings.HasSuffix(name, "_gollm.go") {
			continue
		}
		if !wantTests && strings.HasSuffix(name, "_test.go") {
			continue
		}
		full := filepath.Join(dir, name)
		data, err := os.ReadFile(full)
		if err != nil || hasGollmBuildTag(data) || bytes.Contains(data, []byte("//go:build !gollm")) {
			continue
		}
		af, err := parser.ParseFile(fset, full, data, parser.ParseComments)
		if err != nil || af.Name == nil || af.Name.Name != pkgName {
			continue
		}
		out = append(out, af)
	}
	return out
}

func formatSliceItemName(fnLit *ast.FuncLit) string {
	if fnLit != nil && fnLit.Type != nil && fnLit.Type.Params != nil && len(fnLit.Type.Params.List) > 0 {
		first := fnLit.Type.Params.List[0]
		if len(first.Names) > 0 && first.Names[0].Name != "" && first.Names[0].Name != "_" {
			return first.Names[0].Name
		}
	}
	return "item"
}
