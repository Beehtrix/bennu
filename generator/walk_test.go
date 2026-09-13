// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bilus/live-templ/generator"
)

// TestGeneratePathWalksADirectory checks which directories the walk enters and which it skips.
func TestGeneratePathWalksADirectory(t *testing.T) {
	dir := t.TempDir()
	template := "package main\n\nimport \"github.com/bilus/live-templ/live\"\n\ntempl p(lv live.Ctx) {\n\t<h1>hi</h1>\n}\n"
	for _, sub := range []string{"", "sub", "testdata", ".hidden", "node_modules"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, sub, "p.templ"), []byte(template), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := generator.GeneratePath(dir); err != nil {
		t.Fatal(err)
	}
	for _, sub := range []string{"", "sub"} {
		if _, err := os.Stat(filepath.Join(dir, sub, "p_live.go")); err != nil {
			t.Errorf("the walk missed %s", filepath.Join(sub, "p.templ"))
		}
	}
	for _, sub := range []string{"testdata", ".hidden", "node_modules"} {
		if _, err := os.Stat(filepath.Join(dir, sub, "p_live.go")); err == nil {
			t.Errorf("the walk entered %s", sub)
		}
	}
}
