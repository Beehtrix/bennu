// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree_test

import (
	"testing"

	"github.com/bilus/live-templ/tree"
)

// TestCompareEncodesOnlyChangedSlots checks a diff holds the changed slots
// alone, raw and in index order.
func TestCompareEncodesOnlyChangedSlots(t *testing.T) {
	old := tree.New([]string{"<p>", "</p><i>", "</i><b>", "</b>"})
	old.Set(0, tree.Raw("1"))
	old.Set(1, tree.Raw("same"))
	old.Set(2, tree.Raw("z"))
	next := tree.New([]string{"<p>", "</p><i>", "</i><b>", "</b>"})
	next.Set(0, tree.Raw("<b>2</b>"))
	next.Set(1, tree.Raw("same"))
	next.Set(2, tree.Raw("zz"))

	d, err := tree.Compare(old, next)
	if err != nil {
		t.Fatal(err)
	}
	got, err := d.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"0":"<b>2</b>","2":"zz"}`; string(got) != want {
		t.Fatalf("diff encoded %s, want %s", got, want)
	}
}

// TestCompareEqualTreesEncodeEmpty checks the diff of identical render trees
// encodes as the empty object.
func TestCompareEqualTreesEncodeEmpty(t *testing.T) {
	old := tree.New([]string{"<p>", "</p>"})
	old.Set(0, tree.Raw("1"))
	next := tree.New([]string{"<p>", "</p>"})
	next.Set(0, tree.Raw("1"))

	d, err := tree.Compare(old, next)
	if err != nil {
		t.Fatal(err)
	}
	got, err := d.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "{}" {
		t.Fatalf("equal trees encoded %s, want {}", got)
	}
}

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
