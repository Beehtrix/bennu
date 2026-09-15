// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/live-templ/form"
	"github.com/bilus/live-templ/interpreter"
)

// signupEvent is a form event's values, for a decode.
type signupEvent map[string]string

func (e signupEvent) Value(name string) (string, bool) {
	v, ok := e[name]
	return v, ok
}

// TestSignupTreeMatchesRender checks that stitching the tree gives templ's render, empty and filled.
func TestSignupTreeMatchesRender(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/signup", &url.URL{Path: "/signup"}, nil, false)
	empty, err := mountSignup(lv)
	if err != nil {
		t.Fatal(err)
	}
	filled, err := mountSignup(lv)
	if err != nil {
		t.Fatal(err)
	}
	if err := form.Decode(&filled.Profile, signupEvent{"email": `ada"<b>`, "age": "forty", "agree": "on"}); err != nil {
		t.Fatal(err)
	}
	filled.Profile.Validate(lv)
	for _, s := range []*signup{empty, filled} {
		var w strings.Builder
		if err := signupPage(lv, s).Render(lv, &w); err != nil {
			t.Fatal(err)
		}
		tr, err := signupPageTree(lv, s)
		if err != nil {
			t.Fatal(err)
		}
		if got := string(tr.MarshalHTML()); got != w.String() {
			t.Fatalf("tree stitches to %q, templ renders %q", got, w.String())
		}
	}
}
