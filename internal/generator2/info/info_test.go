package info_test

import (
	"testing"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info"
	"github.com/bilus/bennu/internal/gentest"
)

// hello is a module with one plain template, in page.templ.
var hello = map[string]string{"page.templ": "package page\n\ntempl hello() {\n\t<h1>Hi</h1>\n}\n"}

// firstPackage writes the files into a new module named info.test and
// returns the first loaded package.
func firstPackage(t *testing.T, files map[string]string) *info.Package {
	t.Helper()
	m, err := info.Load(gentest.WriteModule(t, "info.test", files))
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
