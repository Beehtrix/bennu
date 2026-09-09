// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree_test

import (
	"testing"

	"github.com/bilus/live-templ/tree"
)

// TestIfIsTheStringOrNothing checks =If= renders its string when the condition
// holds and nothing when it does not.
func TestIfIsTheStringOrNothing(t *testing.T) {
	on := tree.New([]string{"<input", ">"})
	on.Set(0, tree.If(true, " checked"))
	off := tree.New([]string{"<input", ">"})
	off.Set(0, tree.If(false, " checked"))
	if got := string(on.MarshalHTML()); got != "<input checked>" {
		t.Fatalf("If(true) rendered %q", got)
	}
	if got := string(off.MarshalHTML()); got != "<input>" {
		t.Fatalf("If(false) rendered %q", got)
	}
}

// TestMarshalJSONKeepsMarkupRaw checks markup reaches the wire unescaped, as
// Phoenix sends.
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

// TestUnsetSlotMarshalsEmpty checks a slot nothing filled contributes nothing.
func TestUnsetSlotMarshalsEmpty(t *testing.T) {
	tr := tree.New([]string{"<p>", "</p>"})
	if got := string(tr.MarshalHTML()); got != "<p></p>" {
		t.Errorf("MarshalHTML gave %q, want %q", got, "<p></p>")
	}
	wire, err := tr.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"s":["<p>","</p>"],"0":""}`; string(wire) != want {
		t.Errorf("MarshalJSON gave %s, want %s", wire, want)
	}
}

// TestSetRejectsNil checks =Set= panics on nil, so no slot ever holds nil.
func TestSetRejectsNil(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Set accepted nil")
		}
	}()
	tree.New([]string{"<p>", "</p>"}).Set(0, nil)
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
	wire, err := outer.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"s":["<p>","</p>"],"0":{"s":["<b>","</b>"],"0":"hi"}}`; string(wire) != want {
		t.Errorf("MarshalJSON gave %s, want %s", wire, want)
	}
}

// TestMarshalAgreeWithHTML checks both marshalers agree, or the join mutates.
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
				tr.Set(i, tree.Raw(d))
			}
			html := tr.MarshalHTML()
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
