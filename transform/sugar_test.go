// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform_test

import (
	"strings"
	"testing"

	"github.com/bilus/live-templ/internal/scenarios"
	"github.com/bilus/live-templ/transform"
)

// TestSugar checks that the template of each test case transforms to its wanted template.
func TestSugar(t *testing.T) {
	for _, c := range scenarios.Read[transformCase](t, "testdata/scenarios/sugar.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			tf := parse(t, c.Template)
			if err := transform.Sugar().Apply(tf, packageOf(t, c.State)); err != nil {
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
	for _, c := range scenarios.Read[testCase](t, "testdata/scenarios/sugar-rejects.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			err := transform.Sugar().Apply(parse(t, c.Template), packageOf(t, c.State))
			if err == nil || !strings.Contains(err.Error(), c.ExpectedError) {
				t.Fatalf("Sugar answered %v, want a rejection naming %q", err, c.ExpectedError)
			}
		})
	}
}
