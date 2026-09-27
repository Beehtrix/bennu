// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree_test

import (
	"testing"

	"github.com/bilus/live-templ/tree"
)

// items returns a list of li rows, one per item.
func items(items ...string) *tree.List {
	l := tree.NewList([]string{"<li>", "</li>"})
	for _, item := range items {
		row := l.Row()
		row.Set(0, tree.Raw(item))
		l.Add(row)
	}
	return l
}

// TestListStitchesRows checks a list renders as its rows, and an empty one as nothing.
func TestListStitchesRows(t *testing.T) {
	page := tree.New([]string{"<ul>", "</ul>"})
	page.Set(0, items("a", "b"))
	if got := string(page.MarshalHTML()); got != "<ul><li>a</li><li>b</li></ul>" {
		t.Fatalf("two rows stitched to %q", got)
	}
	page.Set(0, items())
	if got := string(page.MarshalHTML()); got != "<ul></ul>" {
		t.Fatalf("no rows stitched to %q", got)
	}
}

// TestAddRejectsARowOverOtherStatics checks Add panics on a row over other statics.
func TestAddRejectsARowOverOtherStatics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Add accepted a row over other statics")
		}
	}()
	items().Add(tree.New([]string{"<p>", "</p>"}))
}

// TestCompareResendsAListOverOtherStatics checks such a list travels whole under its slot.
func TestCompareResendsAListOverOtherStatics(t *testing.T) {
	old := tree.New([]string{"<ul>", "</ul>"})
	old.Set(0, items("a"))
	next := tree.New([]string{"<ul>", "</ul>"})
	other := tree.NewList([]string{"<li class=\"x\">", "</li>"})
	next.Set(0, other)

	c, changed := tree.Compare(old, next)
	d, ok := c.(tree.Diff)
	if !changed || !ok || d[0] != tree.Change(other) {
		t.Fatalf("Compare gave %v, %v; want the new list under slot 0", c, changed)
	}
}
