// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/interpreter"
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
