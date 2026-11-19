package typecheck_test

import (
	"path/filepath"
	"strings"
	"testing"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
	"github.com/bilus/bennu/internal/gentest"
)

// check writes the files into a new module, type checks its templ files,
// and returns the index with the module's directory and each templ file's
// tree by its path below that directory.
func check(t *testing.T, files map[string]string) (*typecheck.Index, string, map[string]*parser.TemplateFile) {
	t.Helper()
	dir := gentest.WriteModule(t, "typecheck.test", files)
	trees := map[string]*parser.TemplateFile{}
	var sources []typecheck.Source
	for name := range files {
		if !strings.HasSuffix(name, ".templ") {
			continue
		}
		path := filepath.Join(dir, filepath.FromSlash(name))
		tree, err := parser.Parse(path)
		if err != nil {
			t.Fatal(err)
		}
		trees[name] = tree
		base := strings.TrimSuffix(path, ".templ")
		sources = append(sources, typecheck.Source{Path: path, Tree: tree, TemplGoPath: base + "_templ.go", ComponentPath: base + "_live.go"})
	}
	index, err := typecheck.BuildIndex(sources)
	if err != nil {
		t.Fatal(err)
	}
	return index, dir, trees
}

// template returns the template of the name in the tree.
func template(t *testing.T, tree *parser.TemplateFile, name string) *parser.HTMLTemplate {
	t.Helper()
	for _, n := range tree.Nodes {
		if tmpl, ok := n.(*parser.HTMLTemplate); ok && strings.HasPrefix(tmpl.Expression.Value, name+"(") {
			return tmpl
		}
	}
	t.Fatalf("the file has no template %s", name)
	return nil
}
