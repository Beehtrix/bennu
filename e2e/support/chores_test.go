// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/bennu/form"
	"github.com/bilus/bennu/internal/interpreter"
)

// TestChoresTreeMatchesRender checks that stitching the tree gives templ's render, mounted and filled.
func TestChoresTreeMatchesRender(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/chores", &url.URL{Path: "/chores"}, nil, false)
	mounted, err := mountChores(lv)
	if err != nil {
		t.Fatal(err)
	}
	filled, err := mountChores(lv)
	if err != nil {
		t.Fatal(err)
	}
	if err := form.Decode(&filled.New, groupsEvent{"title": {""}}); err != nil {
		t.Fatal(err)
	}
	if err := form.Validate(&filled.New); err != nil {
		t.Fatal(err)
	}
	for _, s := range []*chores{mounted, filled} {
		var w strings.Builder
		if err := choresPage(lv, s).Render(lv, &w); err != nil {
			t.Fatal(err)
		}
		tr, err := choresPageTree(lv, s)
		if err != nil {
			t.Fatal(err)
		}
		if got := string(tr.MarshalHTML()); got != w.String() {
			t.Fatalf("tree stitches to %q, templ renders %q", got, w.String())
		}
	}
}
