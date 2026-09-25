// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/bilus/live-templ/interpreter"
)

func TestAttrsTreeMatchesRender(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/attrs", &url.URL{Path: "/attrs"}, nil, false)
	for _, checked := range []bool{true, false} {
		var b strings.Builder
		if err := attrsPage(lv, "a b", "javascript:alert(1)", checked).Render(lv, &b); err != nil {
			t.Fatal(err)
		}
		// a fresh templ context, as View gives every render
		fresh := lv.WithContext(templ.InitializeContext(lv))
		tr, err := attrsPageTree(fresh, "a b", "javascript:alert(1)", checked)
		if err != nil {
			t.Fatal(err)
		}
		if got := tr.MarshalHTML(); string(got) != b.String() {
			t.Fatalf("tree stitches to %q, templ renders %q", got, b.String())
		}
	}
}
