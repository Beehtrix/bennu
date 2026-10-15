// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc_test

import (
	"testing"

	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/testcases"
)

// TestDeclaringType checks the type that declares each method of a selected type.
func TestDeclaringType(t *testing.T) {
	pkg, err := gosrc.Parse("internal/methodcases", indexOf(t, "internal/methodcases"))
	if err != nil {
		t.Fatal(err)
	}
	type testCase struct{ Description, Selected, Method, Static string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/declaring-type.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			selected, err := gosrc.ParseType(c.Selected)
			if err != nil {
				t.Fatal(err)
			}
			static := ""
			if decl, ok := pkg.DeclaringType(selected, c.Method); ok {
				static = decl.Name
			}
			if static != c.Static {
				t.Errorf("DeclaringType names %q, want %q", static, c.Static)
			}
		})
	}
}

// TestDeclaringTypeRejects checks that DeclaringType names no type for each test case.
func TestDeclaringTypeRejects(t *testing.T) {
	pkg, err := gosrc.Parse("internal/methodcases", indexOf(t, "internal/methodcases"))
	if err != nil {
		t.Fatal(err)
	}
	type testCase struct{ Description, Selected, Method string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/declaring-type-rejects.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			selected, err := gosrc.ParseType(c.Selected)
			if err != nil {
				t.Fatal(err)
			}
			if decl, ok := pkg.DeclaringType(selected, c.Method); ok {
				t.Fatalf("DeclaringType named %s, want no type", decl.Name)
			}
		})
	}
}
