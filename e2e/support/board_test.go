// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/live-templ/interpreter"
)

// TestBoardTreeMatchesRender checks the nested trees stitch to templ's render of
// the board.
func TestBoardTreeMatchesRender(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/board", &url.URL{Path: "/board"}, nil, false)
	b := &board{Left: cell{Count: 1}, Right: cell{Count: 2}}
	var w strings.Builder
	if err := boardPage(lv, b).Render(lv, &w); err != nil {
		t.Fatal(err)
	}
	tr, err := boardPageTree(lv, b)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(tr.MarshalHTML()); got != w.String() {
		t.Fatalf("tree stitches to %q, templ renders %q", got, w.String())
	}
}

// TestBoardDispatchTargetNamesTheCells checks that the generated method on the
// board returns =&b.Right= for ="Right"= and does not return a cell for
// ="Middle"=. Without it the method could return the wrong field, and the walk
// would run a handler on the wrong component.
func TestBoardDispatchTargetNamesTheCells(t *testing.T) {
	b := &board{}
	if right, ok := b.DispatchTarget("Right"); !ok || right != &b.Right {
		t.Fatalf("DispatchTarget(Right) = %v, %v, want the right cell", right, ok)
	}
	if _, ok := b.DispatchTarget("Middle"); ok {
		t.Fatal("DispatchTarget(Middle) found a cell")
	}
}
