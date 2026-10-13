// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform_test

import (
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/testcases"
	"github.com/bilus/bennu/internal/transform"
)

// TestSugar checks that the template of each test case transforms to its wanted template.
func TestSugar(t *testing.T) {
	for _, c := range testcases.Read[transformCase](t, "testdata/testcases/sugar.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			tf := parse(t, c.Template)
			pkg, structs := packageOf(t, c.State)
			if err := transform.ApplyAll(tf, pkg, structs); err != nil {
				t.Fatal(err)
			}
			if got, want := format(t, tf), format(t, parse(t, c.Want)); got != want {
				t.Errorf("transformed to\n%s\nwant\n%s", got, want)
			}
		})
	}
}

// TestSugarRejects checks that the call of each test case fails with the expected error.
func TestSugarRejects(t *testing.T) {
	type testCase struct{ Name, State, Template, ExpectedError string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/sugar-rejects.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			pkg, structs := packageOf(t, c.State)
			err := transform.ApplyAll(parse(t, c.Template), pkg, structs)
			if err == nil || !strings.Contains(err.Error(), c.ExpectedError) {
				t.Fatalf("the transforms answered %v, want a rejection naming %q", err, c.ExpectedError)
			}
		})
	}
}
