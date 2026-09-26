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
	next := func() string { return "n" }
	for _, checked := range []bool{true, false} {
		var b strings.Builder
		if err := attrsPage(lv, "a b", "javascript:alert(1)", checked, next).Render(lv, &b); err != nil {
			t.Fatal(err)
		}
		// a fresh templ context, as View gives every render
		fresh := lv.WithContext(templ.InitializeContext(lv))
		tr, err := attrsPageTree(fresh, "a b", "javascript:alert(1)", checked, next)
		if err != nil {
			t.Fatal(err)
		}
		if got := tr.MarshalHTML(); string(got) != b.String() {
			t.Fatalf("tree stitches to %q, templ renders %q", got, b.String())
		}
	}
}

// TestAClassExpressionRunsOnce counts the runs of a class expression in one
// render of the tree. templ runs it once, and so does the class slot.
func TestAClassExpressionRunsOnce(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/attrs", &url.URL{Path: "/attrs"}, nil, false)
	runs := 0
	next := func() string {
		runs++
		return "n"
	}
	if _, err := attrsPageTree(lv, "a", "/", false, next); err != nil {
		t.Fatal(err)
	}
	if runs != 1 {
		t.Fatalf("one render ran the class expression %d times, want once", runs)
	}
}
