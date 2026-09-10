// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package wire_test

import (
	"testing"

	"github.com/bilus/live-templ/tree"
	"github.com/bilus/live-templ/wire"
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
	got, err := wire.Diff(d)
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
	got, err := wire.Diff(d)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "{}" {
		t.Fatalf("equal trees encoded %s, want {}", got)
	}
}

// TestCompareNestsATreesDiff checks a changed slot inside a nested tree arrives
// under the outer slot's index, and an unchanged nested tree is absent.
func TestCompareNestsATreesDiff(t *testing.T) {
	page := func(left, right string) *tree.Tree {
		p := tree.New([]string{"<p>", "", "</p>"})
		for i, n := range []string{left, right} {
			c := tree.New([]string{"<b>", "</b>"})
			c.Set(0, tree.Raw(n))
			p.Set(i, c)
		}
		return p
	}
	d, err := tree.Compare(page("1", "2"), page("1", "3"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := wire.Diff(d)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"1":{"0":"3"}}`; string(got) != want {
		t.Fatalf("diff encoded %s, want %s", got, want)
	}
}
