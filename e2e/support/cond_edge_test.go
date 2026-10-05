// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/interpreter"
)

// TestCondEdgeRenderMatchesTempl compares templ's HTML with the tree's across the page's states.
func TestCondEdgeRenderMatchesTempl(t *testing.T) {
	even := []*item{{ID: 1, Title: "one"}, {ID: 2, Title: "two"}}
	odd := []*item{{ID: 1, Title: "one", Counter: counter{Count: 1}}, {ID: 2, Title: "two"}}
	for mode := range 3 {
		for count := range 2 {
			for _, items := range [][]*item{nil, even, odd} {
				lv := interpreter.NewCtx(t.Context(), "/cond-edge", &url.URL{Path: "/cond-edge"}, nil, false)
				c := newCondEdge(mode, count, items)
				var b strings.Builder
				if err := condEdgePage(lv, c).Render(lv, &b); err != nil {
					t.Fatal(err)
				}
				tr, err := condEdgePageTree(lv, c)
				if err != nil {
					t.Fatal(err)
				}
				if got := string(tr.MarshalHTML()); got != b.String() {
					t.Errorf("mode %d, count %d, %d items: the tree renders %s, templ %s", mode, count, len(items), got, b.String())
				}
			}
		}
	}
}
