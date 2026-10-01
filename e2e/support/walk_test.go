// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/live-templ/e2e/support/remote"
	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/live"
)

// TestWalkPageHasNoTable checks the generated page state has =DispatchTarget=
// and no table, so an event to the hand walks.
func TestWalkPageHasNoTable(t *testing.T) {
	var state any = &walk{}
	if _, ok := state.(interface{ DispatchTable() live.DispatchTable }); ok {
		t.Fatal("the walk page has a table, so nothing walks")
	}
	if _, ok := state.(interface{ DispatchTarget(string) (any, bool) }); !ok {
		t.Fatal("the walk page has no DispatchTarget")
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
