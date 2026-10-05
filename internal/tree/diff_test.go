// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree_test

import (
	"testing"

	"github.com/bilus/bennu/internal/tree"
)

// TestCompareResendsATreeWithChangedStatics checks a render with other statics
// is the change itself, so the client replaces what it cached.
func TestCompareResendsATreeWithChangedStatics(t *testing.T) {
	old := tree.New([]string{"<p>", "</p>"})
	old.Set(0, tree.Raw("1"))
	next := tree.New([]string{"<other>", "</other>"})
	next.Set(0, tree.Raw("1"))

	c, changed := tree.Compare(old, next)
	if !changed || c != tree.Change(next) {
		t.Fatalf("Compare gave %v, %v; want the new tree", c, changed)
	}
}

// TestCompareResendsANestedTreeWithChangedStatics checks a branch that flipped
// inside a slot travels whole, under that slot's index.
func TestCompareResendsANestedTreeWithChangedStatics(t *testing.T) {
	old := tree.New([]string{"<p>", "</p>"})
	old.Set(0, tree.New([]string{"<b></b>"}))
	next := tree.New([]string{"<p>", "</p>"})
	branch := tree.New([]string{"<i></i>"})
	next.Set(0, branch)

	c, changed := tree.Compare(old, next)
	d, ok := c.(tree.Diff)
	if !changed || !ok || d[0] != tree.Change(branch) {
		t.Fatalf("Compare gave %v, %v; want the branch under slot 0", c, changed)
	}
}
