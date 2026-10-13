// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform_test

import (
	"testing"

	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/testcases"
	"github.com/bilus/bennu/internal/transform"
)

// TestCheckboxHiddenInput checks each transformed template against its wanted template.
func TestCheckboxHiddenInput(t *testing.T) {
	for _, c := range testcases.Read[transformCase](t, "testdata/testcases/checkbox_hidden_input.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			tf := parse(t, c.Template)
			if err := transform.ApplyAll(tf, gosrc.Package{}, formstruct.Structs{}); err != nil {
				t.Fatal(err)
			}
			if got, want := format(t, tf), format(t, parse(t, c.Want)); got != want {
				t.Errorf("transformed to\n%s\nwant\n%s", got, want)
			}
		})
	}
}
