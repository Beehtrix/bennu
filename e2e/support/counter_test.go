// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/live-templ/interpreter"
)

// TestCounterTreeMatchesRender checks the hand-written tree against templ's
// render: stitching the tree must reproduce the render's bytes for the same count.
func TestCounterTreeMatchesRender(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/counter", &url.URL{Path: "/counter"}, nil, false)
	c := &counter{Count: 3}
	var b strings.Builder
	if err := counterPage(lv, c).Render(lv, &b); err != nil {
		t.Fatal(err)
	}
	tr, err := counterPageTree(lv, c)
	if err != nil {
		t.Fatal(err)
	}
	got := tr.MarshalHTML()
	if string(got) != b.String() {
		t.Fatalf("tree stitches to %q, templ renders %q", got, b.String())
	}
}
