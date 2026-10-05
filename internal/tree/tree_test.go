// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree_test

import (
	"testing"

	"github.com/bilus/bennu/internal/tree"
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

// TestSetStoresEmptyMarkupForNil checks that all three nil cases render <p></p>.
func TestSetStoresEmptyMarkupForNil(t *testing.T) {
	var nilTree *tree.Tree
	var nilList *tree.List
	for _, v := range []tree.Dyn{nil, nilTree, nilList} {
		p := tree.New([]string{"<p>", "</p>"})
		p.Set(0, v)
		if got := string(p.MarshalHTML()); got != "<p></p>" {
			t.Errorf("after Set(0, %#v) the tree renders %q, want <p></p>", v, got)
		}
	}
}

// TestSetStoresEmptyMarkupForAForeignType checks that foreign types embedding Tree, List or Dyn render empty slots.
func TestSetStoresEmptyMarkupForAForeignType(t *testing.T) {
	inner := tree.New([]string{"x"})
	for _, v := range []tree.Dyn{struct{ *tree.Tree }{}, struct{ *tree.Tree }{inner}, struct{ *tree.List }{}, struct{ tree.Dyn }{}} {
		p := tree.New([]string{"<p>", "</p>"})
		p.Set(0, v)
		if got := string(p.MarshalHTML()); got != "<p></p>" {
			t.Errorf("after Set(0, %#v) the tree renders %q, want <p></p>", v, got)
		}
	}
}
