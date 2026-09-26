// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/live-templ/interpreter"
)

// TestRawTreeMatchesRender compares the raw page's tree with templ's render in
// both of its states.
func TestRawTreeMatchesRender(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/raw", &url.URL{Path: "/raw"}, nil, false)
	for _, r := range []*raw{{Media: "all"}, {Media: "not all", Count: 3}} {
		var b strings.Builder
		if err := rawPage(lv, r).Render(lv, &b); err != nil {
			t.Fatal(err)
		}
		tr, err := rawPageTree(lv, r)
		if err != nil {
			t.Fatal(err)
		}
		if got := tr.MarshalHTML(); string(got) != b.String() {
			t.Fatalf("tree stitches to %q, templ renders %q", got, b.String())
		}
	}
}
