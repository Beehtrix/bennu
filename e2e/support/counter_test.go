// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/live-templ/component"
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

// TestCounterHandlers checks the generated table lists the counter's two
// handlers and reaches them: =Inc= through the table moves the count.
func TestCounterHandlers(t *testing.T) {
	c := &counter{}
	lv := interpreter.NewCtx(t.Context(), "/counter", &url.URL{Path: "/counter"}, nil, true)
	table := c.DispatchTable()
	if len(table) != 2 || table["counter:Inc"] == nil || table["counter:Dec"] == nil {
		t.Fatalf("the table holds %d handlers, want Inc and Dec", len(table))
	}
	if err := table["counter:Inc"](lv, component.Event{}); err != nil {
		t.Fatal(err)
	}
	if c.Count != 1 {
		t.Fatalf("Inc through the table left the count at %d", c.Count)
	}
}
