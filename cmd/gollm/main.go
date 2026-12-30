// Command gollm compiles standard Go files using gollm/decide markers into
// plain, zero-overhead *_gollm.go files verified by go/types.
//
// Usage:
//
//	gollm generate [--frozen] [--min-confidence 0.70] [--lockfile gollm.lock] <file.go | dir>
//	gollm check    [--frozen] [--min-confidence 0.70] [--lockfile gollm.lock] <file.go | dir>
package main

import (
	"context"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gollm/decision"
	"gollm/transpile"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: gollm <generate|check> [flags] <file.go | dir>")
	}
	cmd := args[0]
	if cmd != "generate" && cmd != "check" {
		return fmt.Errorf("unknown subcommand %q (expected generate or check)", cmd)
	}

	fsFlags := flag.NewFlagSet(cmd, flag.ContinueOnError)
	frozen := fsFlags.Bool("frozen", false, "fail if any model resolution is missing from gollm.lock (0 model calls)")
	minConf := fsFlags.Float64("min-confidence", 0.70, "minimum average forward/reverse confidence floor")
	minMargin := fsFlags.Float64("min-margin", 0.40, "minimum average top-2 probability margin (p1 - p2)")
	lockPath := fsFlags.String("lockfile", "", "path to gollm.lock (default: <target-dir>/gollm.lock)")
	model := fsFlags.String("model", "", "Compile-time decision model (default: GOLLM_HTTP_MODEL or coba:1b)")
	fallbackModel := fsFlags.String("fallback-model", "coba:1b", "Tier-2 escalation model for low-confidence fields (empty disables Tier 2)")
	noLSP := fsFlags.Bool("no-lsp", false, "disable AST/gopls doc-comment context")
	useGopls := fsFlags.Bool("gopls", false, "enable live gopls LSP hover for cross-package symbols")
	tier3 := fsFlags.Bool("tier3", false, "enable Tier-3 code-gen fallback when Tier 1 & Tier 2 fail closed")
	tier3Model := fsFlags.String("tier3-model", "", "Tier-3 code-generation model (implies --tier3; default: GOLLM_TIER3_MODEL or qwen3:0.6b)")
	tier3Endpoint := fsFlags.String("tier3-endpoint", "", "Tier-3 OpenAI-compatible chat completions endpoint (default: GOLLM_TIER3_ENDPOINT)")
	if err := fsFlags.Parse(args[1:]); err != nil {
		return err
	}
	if fsFlags.NArg() != 1 {
		return fmt.Errorf("usage: gollm %s [flags] <file.go | dir>", cmd)
	}
	target := fsFlags.Arg(0)

	files, baseDir, err := collectGenerateFiles(target)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no //go:build gollm or gollm/decide .go files found under %s", target)
	}

	lp := *lockPath
	if lp == "" {
		lp = filepath.Join(baseDir, "gollm.lock")
	}
	lf, err := transpile.ReadLockfile(lp)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	resolvedTier3Model := strings.TrimSpace(*tier3Model)
	if *tier3 && resolvedTier3Model == "" {
		if envModel := strings.TrimSpace(os.Getenv("GOLLM_TIER3_MODEL")); envModel != "" {
			resolvedTier3Model = envModel
		} else if envModel := strings.TrimSpace(os.Getenv("GOLLM_GENERATOR_MODEL")); envModel != "" {
			resolvedTier3Model = envModel
		} else {
			resolvedTier3Model = transpile.DefaultTier3Model
		}
	}

	opts := transpile.Options{
		Lockfile:       lf,
		Frozen:         *frozen,
		MinConfidence:  decision.Probability(*minConf),
		MinMargin:      decision.Probability(*minMargin),
		Model:          *model,
		FallbackModel:  *fallbackModel,
		NoFallback:     *fallbackModel == "",
		DisableContext: *noLSP,
		UseGopls:       *useGopls,
		Tier3Model:     resolvedTier3Model,
		Tier3Endpoint:  strings.TrimSpace(*tier3Endpoint),
	}

	inputs := make([]transpile.InputFile, len(files))
	for i, file := range files {
		src, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		inputs[i] = transpile.InputFile{Filename: file, Source: src}
	}

	results, err := transpile.Files(ctx, inputs, opts)
	if err != nil {
		return err
	}

	for i, file := range files {
		res := results[i]
		for _, tr := range res.Traces {
			if tr.Method == "model" {
				fmt.Printf("  [model]         %s -> %s (fwd=%.2f rev=%.2f)\n", tr.Dest, tr.Selected, tr.FwdConf, tr.RevConf)
			} else if tr.Method == "tier3" {
				fmt.Printf("  [tier3]         %s -> %s (model=%s, %.0fms)\n", tr.Dest, tr.Selected, tr.Model, tr.DurationMs)
			} else {
				fmt.Printf("  [%-13s] %s -> %s\n", tr.Method, tr.Dest, tr.Selected)
			}
		}
		if cmd == "generate" {
			outPath := strings.TrimSuffix(file, ".go") + "_gollm.go"
			if err := os.WriteFile(outPath, res.GoSource, 0o644); err != nil {
				return err
			}
			fmt.Printf("wrote %s\n", outPath)
		} else {
			fmt.Printf("ok    %s\n", file)
		}
	}

	if cmd == "generate" && !*frozen && len(lf.Entries) > 0 {
		if err := lf.Write(lp); err != nil {
			return err
		}
		fmt.Printf("wrote %s (%d entries)\n", lp, len(lf.Entries))
	}
	return nil
}

func collectGenerateFiles(target string) ([]string, string, error) {
	info, err := os.Stat(target)
	if err != nil {
		return nil, "", err
	}
	if !info.IsDir() {
		if !strings.HasSuffix(target, ".go") || strings.HasSuffix(target, "_gollm.go") {
			return nil, "", fmt.Errorf("%s is not a generate input .go file", target)
		}
		return []string{target}, filepath.Dir(target), nil
	}
	var files []string
	err = filepath.WalkDir(target, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_gollm.go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		txt := string(src)
		if strings.Contains(txt, "//go:build gollm") || strings.Contains(txt, `"gollm/decide"`) {
			files = append(files, path)
		}
		return nil
	})
	return files, target, err
}
