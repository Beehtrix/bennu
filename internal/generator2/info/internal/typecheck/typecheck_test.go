package typecheck_test

import (
	"path/filepath"
	"strings"
	"testing"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
	"github.com/bilus/bennu/internal/gentest"
)

// runTypeCheck type checks the declarations of the templ files in the
// files. It fails the test on an error.
func runTypeCheck(t *testing.T, files map[string]string) (decls *typecheck.Declarations, dir string, trees map[string]*parser.TemplateFile) {
	t.Helper()
	decls, dir, trees, err := typeCheck(t, files)
	if err != nil {
		t.Fatal(err)
	}
	return decls, dir, trees
}

// typeCheck type checks the declarations of the templ files in the files,
// and returns their error.
func typeCheck(t *testing.T, files map[string]string) (decls *typecheck.Declarations, dir string, trees map[string]*parser.TemplateFile, err error) {
	t.Helper()
	dir = gentest.WriteModule(t, "typecheck.test", files)
	trees = map[string]*parser.TemplateFile{}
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
	decls, err = typecheck.ParseDeclarations(sources)
	return decls, dir, trees, err
}

// findTemplate finds template by name.
func findTemplate(t *testing.T, tree *parser.TemplateFile, name string) *parser.HTMLTemplate {
	t.Helper()
	for _, n := range tree.Nodes {
		if tmpl, ok := n.(*parser.HTMLTemplate); ok && strings.HasPrefix(tmpl.Expression.Value, name+"(") {
			return tmpl
		}
	}
	t.Fatalf("the file has no template %s", name)
	return nil
}

// lookupExpression returns the definitions' entry for an expression.
func lookupExpression(t *testing.T, defs *typecheck.Definitions, e *parser.Expression) typecheck.Expression {
	t.Helper()
	checked, ok := defs.LookupExpression(e)
	if !ok {
		t.Fatalf("the definitions hold no expression %s", e.Value)
	}
	return checked
}
