// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/livectx"
)

// TestPathsTreeMatchesRender checks that stitching the tree gives templ's render.
func TestPathsTreeMatchesRender(t *testing.T) {
	lv := livectx.New(t.Context(), "/paths", &url.URL{Path: "/paths"}, nil, false)
	s, err := mountPaths(lv)
	if err != nil {
		t.Fatal(err)
	}
	var w strings.Builder
	if err := pathsPage(lv, s).Render(lv, &w); err != nil {
		t.Fatal(err)
	}
	tr, err := pathsPageTree(lv, s)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(tr.MarshalHTML()); got != w.String() {
		t.Fatalf("tree stitches to %q, templ renders %q", got, w.String())
	}
}
