// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/interpreter"
)

// TestUsersTreeMatchesRender checks the two renders agree and the tree consumes the stream.
func TestUsersTreeMatchesRender(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/users", &url.URL{Path: "/users"}, nil, false)
	u := newUsers(newDirectory("ada", "grace"))
	var b strings.Builder
	if err := usersPage(lv, u).Render(lv, &b); err != nil {
		t.Fatal(err)
	}
	tr, err := usersPageTree(lv, u)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(tr.MarshalHTML()); got != b.String() {
		t.Fatalf("tree stitches to %q, templ renders %q", got, b.String())
	}
	again, err := usersPageTree(lv, u)
	if err != nil {
		t.Fatal(err)
	}
	if rows := strings.Count(string(again.MarshalHTML()), "<tr"); rows != 0 {
		t.Fatalf("a second tree render has %d rows, want none: the stream was consumed", rows)
	}
}
