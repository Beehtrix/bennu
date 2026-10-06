// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/bennu/form"
	"github.com/bilus/bennu/internal/interpreter"
)

// signupEvent is a form event's values, for a decode.
type signupEvent map[string]string

func (e signupEvent) Value(name string) (string, bool) {
	v, ok := e[name]
	return v, ok
}

// List returns the input's value as a one-element list, or false if it is absent.
func (e signupEvent) List(name string) ([]string, bool) {
	v, ok := e[name]
	if !ok {
		return nil, false
	}
	return []string{v}, true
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
	filled.Profile.Validate()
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
