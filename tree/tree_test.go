// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree_test

import (
	"testing"

	"github.com/bilus/live-templ/tree"
)

// TestMarshalJSONKeepsMarkupRaw checks that the angle brackets in the statics
// reach the wire as literal characters. Phoenix sends unescaped markup, and
// encoding/json escapes it by default.
func TestMarshalJSONKeepsMarkupRaw(t *testing.T) {
	got, err := tree.New([]string{"<div>hi</div>"}).MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	want := `{"s":["<div>hi</div>"]}`
	if string(got) != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

// TestMarshalHTMLRejectsUnknownDynamic requires every tree dynamic to be a
// pre-escaped string. Any other type is a mistake at the call site, and an error
// is safer than unescaped markup on the page.
func TestMarshalHTMLRejectsUnknownDynamic(t *testing.T) {
	tr := tree.New([]string{"<p>", "</p>"})
	tr.Set(0, 42)
	if _, err := tr.MarshalHTML(); err == nil {
		t.Error("expected an error for an unknown dynamic type, got none")
	}
}

// TestMarshalAgreeWithHTML requires both marshalers to describe the same page.
// The client stitches the statics and dynamics it receives and compares the
// result against the DOM the dead render produced, so any disagreement between
// the two outputs appears in a browser as a mutation on join.
func TestMarshalAgreeWithHTML(t *testing.T) {
	tests := []struct {
		name    string
		statics []string
		dyns    []string
		html    string
		wire    string
	}{
		{"statics only", []string{"<p>hi</p>"}, nil,
			"<p>hi</p>", `{"s":["<p>hi</p>"]}`},
		{"one slot", []string{"<p>", "</p>"}, []string{"hi"},
			"<p>hi</p>", `{"s":["<p>","</p>"],"0":"hi"}`},
		{"markup in a slot", []string{"<p>", "</p>"}, []string{"&amp;"},
			"<p>&amp;</p>", `{"s":["<p>","</p>"],"0":"&amp;"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tr := tree.New(tc.statics)
			for i, d := range tc.dyns {
				tr.Set(i, d)
			}
			html, err := tr.MarshalHTML()
			if err != nil {
				t.Fatal(err)
			}
			if string(html) != tc.html {
				t.Errorf("MarshalHTML: got %s, want %s", html, tc.html)
			}
			wire, err := tr.MarshalJSON()
			if err != nil {
				t.Fatal(err)
			}
			if string(wire) != tc.wire {
				t.Errorf("MarshalJSON: got %s, want %s", wire, tc.wire)
			}
		})
	}
}
