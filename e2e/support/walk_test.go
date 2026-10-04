// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/live-templ/e2e/support/remote"
	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/livegen"
)

// TestWalkPageHasNoTable checks that the generated page state has no dispatch
// table, so an event for the hand must reach it through the component lookup.
func TestWalkPageHasNoTable(t *testing.T) {
	var state any = &walk{}
	if _, ok := state.(interface{ DispatchTable() livegen.DispatchTable }); ok {
		t.Fatal("the walk page has a table, so nothing goes through the lookup")
	}
}

// TestWalkTreeMatchesRender checks the page's tree stitches to templ's render,
// with the hand's markup inside.
func TestWalkTreeMatchesRender(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/walk", &url.URL{Path: "/walk"}, nil, false)
	w := &walk{Hand: remote.Hand{Count: 3}}
	var b strings.Builder
	if err := walkPage(lv, w).Render(lv, &b); err != nil {
		t.Fatal(err)
	}
	tr, err := walkPageTree(lv, w)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(tr.MarshalHTML()); got != b.String() {
		t.Fatalf("tree stitches to %q, templ renders %q", got, b.String())
	}
}
