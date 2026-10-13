// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/gosrc"
)

// transformCase is a test case of a transform's table-driven test.
type transformCase struct{ Name, State, Template, Want string }

// packageOf scans the state's source as a package, or returns an empty package.
func packageOf(t *testing.T, state string) gosrc.Package {
	t.Helper()
	if state == "" {
		return gosrc.Package{}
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
	return pkg
}

// parse parses the template as the only declaration of a file.
func parse(t *testing.T, template string) *parser.TemplateFile {
	t.Helper()
	tf, err := parser.ParseString("package p\n\n" + template + "\n")
	if err != nil {
		t.Fatal(err)
	}
	return tf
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
