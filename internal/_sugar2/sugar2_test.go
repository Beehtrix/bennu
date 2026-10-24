package sugar2

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/srcmatch"
	"github.com/bilus/bennu/internal/testcases"
)

// rows lists the sugar spec rows the sketch covers.
var rows = []string{
	"a handler gains lv",
	"lv by another name",
	"a call with lv alone is the method",
	"a phx-value attribute stays as written",
	"a template without lv stays as written",
	"a method named On gets the sugar",
	"an argument becomes a phx-value attribute",
	"an argument may be an expression",
	"two arguments name two parameters",
	"a handler without lv takes its values the same way",
}

// rejects lists the sugar's rejections the sketch covers.
var rejects = []string{
	"more arguments than parameters",
	"fewer arguments than parameters",
	"a call without arguments",
	"a method missing from the scan",
	"the same value from the element and the call",
}

type specRow struct{ Name, State, Template, Want, ExpectedError string }

// TestSugar runs the covered rows of the sugar spec through the sketch.
func TestSugar(t *testing.T) {
	cases := testcases.Read[specRow](t, "../transform/testdata/testcases/sugar.yaml")
	t.Logf("%d of %d sugar rows covered", len(rows), len(cases))
	for _, name := range rows {
		c := row(t, cases, name)
		t.Run(name, func(t *testing.T) { accept(t, c) })
	}
}

// TestSugarRejects runs the covered rejections of the sugar spec through the sketch.
func TestSugarRejects(t *testing.T) {
	cases := testcases.Read[specRow](t, "../transform/testdata/testcases/sugar-rejects.yaml")
	t.Logf("%d of %d rejections covered", len(rejects), len(cases))
	for _, name := range rejects {
		c := row(t, cases, name)
		t.Run(name, func(t *testing.T) { reject(t, c) })
	}
}

// accept checks that the row's template transforms to its want.
func accept(t *testing.T, c specRow) {
	t.Helper()
	tf := parse(t, c.Template)
	pkg, structs := packageOf(t, c.State)
	if err := Sugar(tf, pkg, structs); err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	if err := tf.Write(&b); err != nil {
		t.Fatal(err)
	}
	if _, err := srcmatch.Match(wrap(c.Want), b.String()); err != nil {
		t.Errorf("%v\ntransformed to\n%s\nwant\n%s", err, b.String(), c.Want)
	}
}

// reject checks that the row's template fails with the expected error.
func reject(t *testing.T, c specRow) {
	t.Helper()
	pkg, structs := packageOf(t, c.State)
	err := Sugar(parse(t, c.Template), pkg, structs)
	if err == nil || !strings.Contains(err.Error(), c.ExpectedError) {
		t.Fatalf("the sketch answered %v, want a rejection naming %q", err, c.ExpectedError)
	}
}

// row finds a spec row by name.
func row(t *testing.T, cases []specRow, name string) specRow {
	t.Helper()
	i := slices.IndexFunc(cases, func(c specRow) bool { return c.Name == name })
	if i < 0 {
		t.Fatalf("no spec row %q", name)
	}
	return cases[i]
}

// parse parses a template as the spec harness does.
func parse(t *testing.T, template string) *parser.TemplateFile {
	t.Helper()
	tf, err := parser.ParseString(wrap(template))
	if err != nil {
		t.Fatal(err)
	}
	return tf
}

// wrap puts a template, or a want, in a file of package p that imports bennu.
func wrap(template string) string {
	return "package p\n\n" + template + "\n\nimport \"github.com/bilus/bennu\"\n"
}

// packageOf scans the state's source into a package and its form structs.
func packageOf(t *testing.T, state string) (gosrc.Package, formstruct.Structs) {
	t.Helper()
	if state == "" {
		return gosrc.Package{}, formstruct.Structs{}
	}
	dir := t.TempDir()
	src := "package p\n\nimport (\n\t\"github.com/bilus/bennu/form\"\n\t\"github.com/bilus/bennu\"\n)\n\n" + state + "\n"
	if err := os.WriteFile(filepath.Join(dir, "state.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	index, err := gosrc.NewPackageIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := gosrc.Parse(dir, index)
	if err != nil {
		t.Fatal(err)
	}
	structs, err := formstruct.Read(pkg)
	if err != nil {
		t.Fatal(err)
	}
	return pkg, structs
}
