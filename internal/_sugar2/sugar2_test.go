package sugar2

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/srcmatch"
	"github.com/bilus/bennu/internal/testcases"
)

type specRow struct{ Name, State, Template, Want, Want2, ExpectedError, ExpectedError2, Sugar2 string }

// TestSugar runs the sugar spec against the sketch using the rows marked for sugar2.
func TestSugar(t *testing.T) {
	eachRow(t, "../transform/testdata/testcases/sugar.yaml", accept)
}

// TestSugarRejects runs the sugar rejection cases against the sketch using the rows marked for sugar2.
func TestSugarRejects(t *testing.T) {
	eachRow(t, "../transform/testdata/testcases/sugar-rejects.yaml", reject)
}

// eachRow runs supported sugar2 rows from the spec file and skips all others.
func eachRow(t *testing.T, path string, run func(*testing.T, specRow)) {
	t.Helper()
	cases := testcases.Read[specRow](t, path)
	covered := 0
	for _, c := range cases {
		if c.Sugar2 != "yes" {
			t.Run(c.Name, func(t *testing.T) { t.Skip("not supported by sugar2 yet") })
			continue
		}
		covered++
		t.Run(c.Name, func(t *testing.T) { run(t, c) })
	}
	t.Logf("%d of %d rows covered", covered, len(cases))
}

// accept checks that transforming the row's template produces its expected output.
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
	want := c.Want
	if c.Want2 != "" {
		want = c.Want2 // sugar2's own expectation, where its output differs from the sugar's
	}
	if _, err := srcmatch.Match(wrap(want), b.String()); err != nil {
		t.Errorf("%v\ntransformed to\n%s\nwant\n%s", err, b.String(), want)
	}
}

// reject checks that transforming the row's template fails with the expected error.
func reject(t *testing.T, c specRow) {
	t.Helper()
	pkg, structs := packageOf(t, c.State)
	err := Sugar(parse(t, c.Template), pkg, structs)
	expected := c.ExpectedError
	if c.ExpectedError2 != "" {
		expected = c.ExpectedError2 // sugar2's own rejection, where its message differs from the sugar's
	}
	if err == nil || !strings.Contains(err.Error(), expected) {
		t.Fatalf("the sketch answered %v, want a rejection naming %q", err, expected)
	}
}

// parse uses the same template parsing as the spec harness.
func parse(t *testing.T, template string) *parser.TemplateFile {
	t.Helper()
	tf, err := parser.ParseString(wrap(template))
	if err != nil {
		t.Fatal(err)
	}
	return tf
}

// wrap places a template or expected output in a package p file with a bennu import.
func wrap(template string) string {
	return "package p\n\n" + template + "\n\nimport \"github.com/bilus/bennu\"\n"
}

// packageOf scans the state source to obtain its package and form structs.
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
