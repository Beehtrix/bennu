// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package formstruct_test

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bilus/bennu/form"
	"github.com/bilus/bennu/internal/forminfo"
	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/formstruct/internal/fixture"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/testcases"
)

// TestReadRejects checks the message of Read for each test case's form struct.
func TestReadRejects(t *testing.T) {
	type readCase struct{ Name, Decls, Fields, Rejects string }
	for _, c := range testcases.Read[readCase](t, "testdata/testcases/read-rejects.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			_, err := formstruct.Read(parseStruct(t, c.Decls, c.Fields))
			switch {
			case c.Rejects == "" && err != nil:
				t.Fatalf("Read rejected the form struct: %v", err)
			case c.Rejects != "" && (err == nil || !strings.Contains(err.Error(), c.Rejects)):
				t.Fatalf("Read answered %v, want a rejection naming %q", err, c.Rejects)
			}
		})
	}
}

// parseStruct scans a package declaring decls and S, a form struct with the fields.
func parseStruct(t *testing.T, decls, fields string) gosrc.Package {
	t.Helper()
	dir := t.TempDir()
	src := "package fixture\n\nimport \"github.com/bilus/bennu/form\"\n\n" + decls + "\n\ntype S struct {\n\tform.Form\n\t" + fields + "\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "s.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return parse(t, dir)
}

// parse scans the directory with its index.
func parse(t *testing.T, dir string) gosrc.Package {
	t.Helper()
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

// TestTwoReadingsAgree compares the fixture's fields read from source and through reflect, texts aside.
func TestTwoReadingsAgree(t *testing.T) {
	structs, err := formstruct.Read(parse(t, "internal/fixture"))
	if err != nil {
		t.Fatal(err)
	}
	s, ok := structs.Lookup(gosrc.TypeRef{Text: "Every", Name: "Every"})
	if !ok {
		t.Fatal("Read did not find Every")
	}
	want, err := forminfo.FromReflect(reflect.TypeFor[fixture.Every]())
	if err != nil {
		t.Fatal(err)
	}
	got := s.Fields()
	if len(got) == 0 {
		t.Fatal("the source gives no tagged fields")
	}
	for i := range got {
		got[i] = withoutText(got[i])
	}
	for i := range want {
		want[i] = withoutText(want[i])
	}
	if !slices.Equal(got, want) {
		t.Fatalf("the source gives %v, and reflect gives %v", got, want)
	}
}

// withoutText returns the field with its type's text cleared.
func withoutText(f forminfo.Field) forminfo.Field {
	return forminfo.NewField(f.Index, f.Name, forminfo.NewFieldType("", f.Type.Kind(), f.Type.Elem()), f.Tags)
}

// TestImportPathNamesTheFormPackage checks ImportPath against form.Form's package path.
func TestImportPathNamesTheFormPackage(t *testing.T) {
	if got := reflect.TypeFor[form.Form]().PkgPath(); got != formstruct.ImportPath {
		t.Fatalf("ImportPath is %q, and form.Form lives in %q", formstruct.ImportPath, got)
	}
}
