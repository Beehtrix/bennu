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

// TestSetRejectsNil checks =Set= panics on nil, so no slot ever holds nil.
func TestSetRejectsNil(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Set accepted nil")
		}
	}()
	tree.New([]string{"<p>", "</p>"}).Set(0, nil)
}
