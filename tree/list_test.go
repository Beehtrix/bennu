// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree_test

import (
	"testing"

	"github.com/bilus/live-templ/tree"
)

// items returns a list of li rows, one per item, keyed by the item.
func items(t *testing.T, items ...string) *tree.List {
	t.Helper()
	l := tree.NewList([]string{"<li>", "</li>"})
	for _, item := range items {
		row := l.Row()
		row.Set(0, tree.Raw(item))
		if err := row.Add(item); err != nil {
			t.Fatal(err)
		}
	}
	return l
}

// TestListStitchesRows checks a list renders as its rows, and an empty one as nothing.
func TestListStitchesRows(t *testing.T) {
	page := tree.New([]string{"<ul>", "</ul>"})
	page.Set(0, items(t, "a", "b"))
	if got := string(page.MarshalHTML()); got != "<ul><li>a</li><li>b</li></ul>" {
		t.Fatalf("two rows stitched to %q", got)
	}
	page.Set(0, items(t))
	if got := string(page.MarshalHTML()); got != "<ul></ul>" {
		t.Fatalf("no rows stitched to %q", got)
	}
}

// TestAddRejectsASecondAdd adds one row twice and wants an error.
func TestAddRejectsASecondAdd(t *testing.T) {
	l := items(t)
	row := l.Row()
	if err := row.Add("a"); err != nil {
		t.Fatal(err)
	}
	if err := row.Add("b"); err == nil {
		t.Fatal("Add accepted one row twice")
	}
	if len(l.Rows) != 1 {
		t.Fatalf("the list has %d rows, want 1", len(l.Rows))
	}
}

// TestAddRejectsADuplicateKey adds a second row under the key a and wants an error.
func TestAddRejectsADuplicateKey(t *testing.T) {
	if err := items(t, "a").Row().Add("a"); err == nil {
		t.Fatal("Add accepted a second row with the key a")
	}
}

// TestCompareResendsAListOverOtherStatics checks such a list travels whole under its slot.
func TestCompareResendsAListOverOtherStatics(t *testing.T) {
	old := tree.New([]string{"<ul>", "</ul>"})
	old.Set(0, items(t, "a"))
	next := tree.New([]string{"<ul>", "</ul>"})
	other := tree.NewList([]string{"<li class=\"x\">", "</li>"})
	next.Set(0, other)

	c, changed := tree.Compare(old, next)
	d, ok := c.(tree.Diff)
	if !changed || !ok || d[0] != tree.Change(other) {
		t.Fatalf("Compare gave %v, %v; want the new list under slot 0", c, changed)
	}
}
