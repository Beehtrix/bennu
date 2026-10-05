// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree_test

import (
	"testing"

	"github.com/a-h/templ"
	"github.com/bilus/bennu/internal/tree"
)

func sameAsTempl[T ~string | ~int | ~bool](t *testing.T, v T) {
	t.Helper()
	joined, err := templ.JoinStringErrs(v)
	if err != nil {
		t.Fatal(err)
	}
	if want, got := templ.EscapeString(joined), string(tree.Text(v)); got != want {
		t.Errorf("Text(%v) = %q, templ writes %q", v, got, want)
	}
}

// TestTextMatchesTemplEscaping checks a slot's value comes out of Text exactly
// as templ's own escaping writes it.
func TestTextMatchesTemplEscaping(t *testing.T) {
	sameAsTempl(t, "<b>&amp;</b>")
	sameAsTempl(t, `a "quoted" 'one'`)
	sameAsTempl(t, 70)
	sameAsTempl(t, true)
}
