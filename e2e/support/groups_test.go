// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/bennu/form"
	"github.com/bilus/bennu/internal/interpreter"
)

// groupsEvent supplies every input value from a form event to decoding tests.
type groupsEvent map[string][]string

// Value returns the input's last value, or false if it has no values.
func (e groupsEvent) Value(name string) (string, bool) {
	vs := e[name]
	if len(vs) == 0 {
		return "", false
	}
	return vs[len(vs)-1], true
}

// List returns all values for the input and reports whether its name is present.
func (e groupsEvent) List(name string) ([]string, bool) {
	vs, ok := e[name]
	return vs, ok
}

// TestGroupsTreeMatchesRender checks that the stitched tree matches templ's
// render for both the mounted form and the filled form.
func TestGroupsTreeMatchesRender(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/groups", &url.URL{Path: "/groups"}, nil, false)
	mounted, err := mountGroups(lv)
	if err != nil {
		t.Fatal(err)
	}
	filled, err := mountGroups(lv)
	if err != nil {
		t.Fatal(err)
	}
	if err := form.Decode(&filled.Choice, groupsEvent{"colors[]": {"", "red", "", "blue"}, "shade": {"dark"}, "finish[]": {"", "gloss", ""}}); err != nil {
		t.Fatal(err)
	}
	for _, g := range []*groups{mounted, filled} {
		var w strings.Builder
		if err := groupsPage(lv, g).Render(lv, &w); err != nil {
			t.Fatal(err)
		}
		tr, err := groupsPageTree(lv, g)
		if err != nil {
			t.Fatal(err)
		}
		if got := string(tr.MarshalHTML()); got != w.String() {
			t.Fatalf("tree stitches to %q, templ renders %q", got, w.String())
		}
	}
}
