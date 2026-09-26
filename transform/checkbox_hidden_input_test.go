// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform_test

import (
	"testing"

	"github.com/bilus/live-templ/gosrc"
	"github.com/bilus/live-templ/internal/scenarios"
	"github.com/bilus/live-templ/transform"
)

// TestCheckboxHiddenInput checks the transformed template of each test case against its wanted template.
func TestCheckboxHiddenInput(t *testing.T) {
	for _, c := range scenarios.Read[transformCase](t, "testdata/scenarios/checkbox_hidden_input.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			tf := parse(t, c.Template)
			if err := transform.CheckboxHiddenInput().Apply(tf, gosrc.Package{}); err != nil {
				t.Fatal(err)
			}
			if got, want := format(t, tf), format(t, parse(t, c.Want)); got != want {
				t.Errorf("transformed to\n%s\nwant\n%s", got, want)
			}
		})
	}
}
