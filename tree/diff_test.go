// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree_test

import (
	"testing"

	"github.com/bilus/live-templ/tree"
)

// TestCompareRejectsChangedStatics checks a diff of render trees with different
// statics is an error.
func TestCompareRejectsChangedStatics(t *testing.T) {
	old := tree.New([]string{"<p>", "</p>"})
	old.Set(0, tree.Raw("1"))
	next := tree.New([]string{"<other>", "</other>"})
	next.Set(0, tree.Raw("1"))

	if _, err := tree.Compare(old, next); err == nil {
		t.Fatal("Compare accepted changed statics")
	}
}

// TestCompareRejectsChangedStaticsInATree checks a nested tree's statics are
// held to the same rule as the page's.
func TestCompareRejectsChangedStaticsInATree(t *testing.T) {
	old := tree.New([]string{"<p>", "</p>"})
	old.Set(0, tree.New([]string{"<b></b>"}))
	next := tree.New([]string{"<p>", "</p>"})
	next.Set(0, tree.New([]string{"<i></i>"}))

	if _, err := tree.Compare(old, next); err == nil {
		t.Fatal("Compare accepted changed statics in a nested tree")
	}
}
