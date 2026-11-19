package info_test

import (
	"os"
	"path/filepath"
	"testing"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info"
)

// firstPackage writes the templ source as page.templ in a new directory and
// returns the first loaded package.
func firstPackage(t *testing.T, source string) *info.Package {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "page.templ"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := info.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	pkgs := m.Packages()
	if len(pkgs) != 1 {
		t.Fatalf("got %d packages, want 1", len(pkgs))
	}
	return pkgs[0]
}

// firstTemplate returns the first template of the package's only file.
func firstTemplate(t *testing.T, p *info.Package) *parser.HTMLTemplate {
	t.Helper()
	files := p.Files()
	if len(files) != 1 {
		t.Fatalf("got %d files, want 1", len(files))
	}
	for _, n := range files[0].Tree().Nodes {
		if tmpl, ok := n.(*parser.HTMLTemplate); ok {
			return tmpl
		}
	}
	t.Fatal("the file has no template")
	return nil
}
