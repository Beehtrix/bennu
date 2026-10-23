// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/generator"
	"github.com/bilus/bennu/internal/transform"
)

// TestARejectionWritesNoFile checks that a template rejected while its file is generated leaves no file.
func TestARejectionWritesNoFile(t *testing.T) {
	runTestCases(t, "rejection-writes-nothing", func(t *testing.T, c generatorCase) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "state.go"), "package fixture\n\nimport \"github.com/bilus/bennu\"\n\n"+c.State+"\n")
		_, err := generateIn(t, dir, c.Template)
		checkRejected(t, c, err)
		for _, name := range []string{"p_templ.go", "p_live.go"} {
			if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
				t.Fatalf("the rejection left %s", name)
			}
		}
	})
}

// TestARejectedFileLeavesTheOtherFilesUnwritten generates a directory whose second file the bennu CLI rejects.
func TestARejectedFileLeavesTheOtherFilesUnwritten(t *testing.T) {
	dir := t.TempDir()
	head := "package fixture\n\nimport \"github.com/bilus/bennu\"\n\n"
	writeFile(t, filepath.Join(dir, "state.go"), head+"type B struct{ M map[string]int }\n")
	writeFile(t, filepath.Join(dir, "a.templ"), head+"templ a(lv bennu.Ctx, b *B) {\n\t<p>a</p>\n}\n")
	writeFile(t, filepath.Join(dir, "b.templ"), head+"templ q(lv bennu.Ctx, b *B) {\n\tfor k := range b.M {\n\t\t<b key={ k }>{ k }</b>\n\t}\n}\n")
	if err := generator.Generate(dir, transform.Default()...); err == nil || !strings.Contains(err.Error(), "fresh order") {
		t.Fatalf("bennu answered %v, want a rejection naming fresh order", err)
	}
	for _, name := range []string{"a_templ.go", "a_live.go", "b_templ.go", "b_live.go"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			t.Fatalf("the rejection left %s", name)
		}
	}
}
