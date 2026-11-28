// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform_test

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
	"github.com/bilus/bennu/internal/transform"
)

// transformCase is a row of a transform's spec: Want is a pattern for Match, and ExpectedError part of a rejection.
type transformCase struct{ Name, State, Template, Want, ExpectedError string }

// matchCases runs each row's template through the rewrites, in order, and matches the result against its want.
func matchCases(t *testing.T, cases string, rewrites ...transform.RewriteFn) {
	t.Helper()
	for _, c := range testcases.Read[transformCase](t, cases) {
		t.Run(c.Name, func(t *testing.T) {
			tf := parse(t, c.Template)
			pkg, structs := packageOf(t, c.State)
			apply(t, tf, pkg, structs, rewrites)
			got := format(t, tf)
			if _, err := srcmatch.Match(wrap(c.Want), got); err != nil {
				t.Errorf("%v\ntransformed to\n%s\nwant\n%s", err, got, c.Want)
			}
		})
	}
}

// rejectCases runs each row's template through the rewrites and checks the rejection it expects.
func rejectCases(t *testing.T, cases string, rewrites ...transform.RewriteFn) {
	t.Helper()
	for _, c := range testcases.Read[transformCase](t, cases) {
		t.Run(c.Name, func(t *testing.T) {
			pkg, structs := packageOf(t, c.State)
			err := rejection(t, parse(t, c.Template), pkg, structs, rewrites)
			if !strings.Contains(err.Error(), c.ExpectedError) {
				t.Fatalf("the transforms answered %v, want a rejection naming %q", err, c.ExpectedError)
			}
		})
	}
}

// apply runs the rewrites on the file, in order.
func apply(t *testing.T, tf *parser.TemplateFile, pkg gosrc.Package, structs formstruct.Structs, rewrites []transform.RewriteFn) {
	t.Helper()
	for _, fn := range rewrites {
		if err := fn(tf, pkg, structs); err != nil {
			t.Fatalf("the transforms rejected the template: %v", err)
		}
	}
}

// rejection returns the error of the first rewrite that rejects the file.
func rejection(t *testing.T, tf *parser.TemplateFile, pkg gosrc.Package, structs formstruct.Structs, rewrites []transform.RewriteFn) error {
	t.Helper()
	for _, fn := range rewrites {
		if err := fn(tf, pkg, structs); err != nil {
			return err
		}
	}
	t.Fatal("the transforms accepted the template, want a rejection")
	return nil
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

// parse parses the template, with bennu's import after it.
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

// format returns the file's text from templ's formatter.
func format(t *testing.T, tf *parser.TemplateFile) string {
	t.Helper()
	var b strings.Builder
	if err := tf.Write(&b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}
