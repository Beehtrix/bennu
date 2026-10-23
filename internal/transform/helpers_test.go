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
	"github.com/bilus/bennu/internal/transform"
)

// transformCase is a test case of a transform's table-driven test.
type transformCase struct{ Name, State, Template, Want string }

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
	tf, err := parser.ParseString("package p\n\n" + template + "\n\nimport \"github.com/bilus/bennu\"\n")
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

// rewrite applies the default transforms to the file.
func rewrite(tf *parser.TemplateFile, pkg gosrc.Package, structs formstruct.Structs) error {
	for _, fn := range transform.Default() {
		if err := fn(tf, pkg, structs); err != nil {
			return err
		}
	}
	return nil
}
