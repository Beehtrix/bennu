// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/bilus/bennu/internal/interpreter"
)

// TestGreetTreeMatchesRender compares the greet page's tree with templ's render
// for both names. The first button writes =greet='s function, and the plain call
// =@greet("page")= reuses it from the render's record.
func TestGreetTreeMatchesRender(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/greet", &url.URL{Path: "/greet"}, nil, false)
	for _, name := range []string{"alice", "bob"} {
		g := &greeter{Name: name}
		var b strings.Builder
		if err := greetPage(lv, g).Render(lv, &b); err != nil {
			t.Fatal(err)
		}
		// a fresh templ context, as View gives every render
		fresh := lv.WithContext(templ.InitializeContext(lv))
		tr, err := greetPageTree(fresh, g)
		if err != nil {
			t.Fatal(err)
		}
		if got := tr.MarshalHTML(); string(got) != b.String() {
			t.Fatalf("tree stitches to %q, templ renders %q", got, b.String())
		}
	}
}
