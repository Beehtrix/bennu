// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/livectx"
)

// TestFormValueTreeMatchesRender checks that stitching the tree gives templ's render.
func TestFormValueTreeMatchesRender(t *testing.T) {
	lv := livectx.New(t.Context(), "/form-value", &url.URL{Path: "/form-value"}, nil, false)
	s, err := mountFormValue(lv)
	if err != nil {
		t.Fatal(err)
	}
	var w strings.Builder
	if err := formValuePage(lv, s).Render(lv, &w); err != nil {
		t.Fatal(err)
	}
	tr, err := formValuePageTree(lv, s)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(tr.MarshalHTML()); got != w.String() {
		t.Fatalf("tree stitches to %q, templ renders %q", got, w.String())
	}
}
