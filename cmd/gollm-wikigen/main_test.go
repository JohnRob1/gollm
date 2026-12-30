package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestWikiDecisionDocsInSync fails if any prompt in transpile/*.go drifts from
// the committed wiki/decision/*.md pages. Fix by running:
//
//	go generate ./cmd/gollm-wikigen
func TestWikiDecisionDocsInSync(t *testing.T) {
	wantFiles, err := renderAllWikiFiles()
	if err != nil {
		t.Fatalf("renderAllWikiFiles: %v", err)
	}
	outDir := filepath.Join("..", "..", "wiki", "decision")
	for name, want := range wantFiles {
		path := filepath.Join(outDir, name)
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("missing generated wiki file %s (run `go generate ./cmd/gollm-wikigen`): %v", path, err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("wiki file %s is out of date with code/prompts (run `go generate ./cmd/gollm-wikigen`)", path)
		}
	}
}
