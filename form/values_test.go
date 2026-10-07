// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package form_test

import (
	"testing"

	"github.com/bilus/bennu/form"
	"github.com/bilus/bennu/internal/testcases"
)

// TestDecodeReadsTheClientsUnusedMarker checks each input with the client's marker counts as unused.
func TestDecodeReadsTheClientsUnusedMarker(t *testing.T) {
	type nested struct {
		form.Form
		Email      string   `form:"email"`
		UserEmail  string   `form:"user[email]"`
		Colors     []string `form:"colors[]"`
		PostColors []string `form:"post[colors][]"`
		Deep       string   `form:"a[b][c]"`
	}
	type testCase struct{ Name, Marker string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/unused-marker.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			var f nested
			if err := form.Decode(&f, lists{c.Name: {""}, c.Marker: {""}}); err != nil {
				t.Fatal(err)
			}
			if f.Used(c.Name) {
				t.Errorf("%s with the marker %s is used", c.Name, c.Marker)
			}
		})
	}
}
