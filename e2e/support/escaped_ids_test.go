// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/livectx"
)

// TestEscapedIDsTreeMatchesRender checks that stitching the tree gives templ's render.
func TestEscapedIDsTreeMatchesRender(t *testing.T) {
	lv := livectx.New(t.Context(), "/escaped-ids", &url.URL{Path: "/escaped-ids"}, nil, false)
	s, err := mountEscapedIDs(lv)
	if err != nil {
		t.Fatal(err)
	}
	var w strings.Builder
	if err := escapedIDsPage(lv, s).Render(lv, &w); err != nil {
		t.Fatal(err)
	}
	tr, err := escapedIDsPageTree(lv, s)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(tr.MarshalHTML()); got != w.String() {
		t.Fatalf("tree stitches to %q, templ renders %q", got, w.String())
	}
}
