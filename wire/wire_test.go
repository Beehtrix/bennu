// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package wire_test

import (
	"testing"

	"github.com/bilus/live-templ/tree"
	"github.com/bilus/live-templ/wire"
)

// TestRenderedKeepsMarkupRaw checks markup reaches the wire unescaped, as
// Phoenix sends.
func TestRenderedKeepsMarkupRaw(t *testing.T) {
	got, err := wire.Rendered(tree.New([]string{"<div>hi</div>"}))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"s":["<div>hi</div>"]}`
	if string(got) != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

// TestUnsetSlotRendersEmpty checks a slot nothing filled contributes nothing,
// in the markup and on the wire.
func TestUnsetSlotRendersEmpty(t *testing.T) {
	tr := tree.New([]string{"<p>", "</p>"})
	if got := string(tr.MarshalHTML()); got != "<p></p>" {
		t.Errorf("MarshalHTML gave %q, want %q", got, "<p></p>")
	}
	rendered, err := wire.Rendered(tr)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"s":["<p>","</p>"],"0":""}`; string(rendered) != want {
		t.Errorf("Rendered gave %s, want %s", rendered, want)
	}
}

// TestTreeInASlotNestsOnTheWire checks a tree in a slot stitches into the markup
// and nests under the slot's index on the wire.
func TestTreeInASlotNestsOnTheWire(t *testing.T) {
	inner := tree.New([]string{"<b>", "</b>"})
	inner.Set(0, tree.Text("hi"))
	outer := tree.New([]string{"<p>", "</p>"})
	outer.Set(0, inner)
	if got, want := string(outer.MarshalHTML()), "<p><b>hi</b></p>"; got != want {
		t.Errorf("MarshalHTML gave %q, want %q", got, want)
	}
	rendered, err := wire.Rendered(outer)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"s":["<p>","</p>"],"0":{"s":["<b>","</b>"],"0":"hi"}}`; string(rendered) != want {
		t.Errorf("Rendered gave %s, want %s", rendered, want)
	}
}

// TestRenderedAgreesWithHTML checks the wire and the markup agree, or the join
// mutates.
func TestRenderedAgreesWithHTML(t *testing.T) {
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
				tr.Set(i, tree.Raw(d))
			}
			html := tr.MarshalHTML()
			if string(html) != tc.html {
				t.Errorf("MarshalHTML: got %s, want %s", html, tc.html)
			}
			rendered, err := wire.Rendered(tr)
			if err != nil {
				t.Fatal(err)
			}
			if string(rendered) != tc.wire {
				t.Errorf("Rendered: got %s, want %s", rendered, tc.wire)
			}
		})
	}
}
