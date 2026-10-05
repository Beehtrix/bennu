// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package wire_test

import (
	"encoding/json"
	"testing"

	"github.com/bilus/bennu/internal/testcases"
	"github.com/bilus/bennu/internal/tree"
	"github.com/bilus/bennu/internal/wire"
)

// rows builds a list from JSON statics and keyed rows.
func rows(t *testing.T, statics, rows string) *tree.List {
	t.Helper()
	return fill(t, tree.NewList(decode[[]string](t, statics)), rows)
}

// fill adds rows given as JSON to the list, each row its key first.
func fill(t *testing.T, l *tree.List, rows string) *tree.List {
	t.Helper()
	for _, keyed := range decode[[][]string](t, rows) {
		row := l.Row()
		for i, d := range keyed[1:] {
			row.Set(i, tree.Raw(d))
		}
		if err := row.Add(keyed[0]); err != nil {
			t.Fatal(err)
		}
	}
	return l
}

// decode unmarshals a test case's JSON into T.
func decode[T any](t *testing.T, text string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// inList puts a list into the one slot of a page.
func inList(l *tree.List) *tree.Tree {
	page := tree.New([]string{"<ul>", "</ul>"})
	page.Set(0, l)
	return page
}

// TestRenderedList checks the wire form of each list.
func TestRenderedList(t *testing.T) {
	type testCase struct{ Name, Statics, Rows, Wire string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/rendered-list.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			got, err := wire.Rendered(inList(rows(t, c.Statics, c.Rows)))
			if err != nil {
				t.Fatal(err)
			}
			if want := `{"s":["<ul>","</ul>"],"0":` + c.Wire + `}`; string(got) != want {
				t.Errorf("Rendered gave %s, want %s", got, want)
			}
		})
	}
}

// TestRenderedRootMarksTheTree checks a root tree writes "r" after its statics.
func TestRenderedRootMarksTheTree(t *testing.T) {
	root := tree.NewRoot([]string{"<li>", "</li>"})
	root.Set(0, tree.Raw("a"))
	got, err := wire.Rendered(root)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"s":["<li>","</li>"],"r":1,"0":"a"}`; string(got) != want {
		t.Errorf("Rendered gave %s, want %s", got, want)
	}
}

// TestListNestsOnTheWire checks nested values in a row nest under the row's slot.
func TestListNestsOnTheWire(t *testing.T) {
	inner := tree.New([]string{"<b>", "</b>"})
	inner.Set(0, tree.Raw("a"))
	l := tree.NewList([]string{"<li>", "", "</li>"})
	row := l.Row()
	row.Set(0, inner)
	row.Set(1, rows(t, `["<i>","</i>"]`, `[["x","x"],["y","y"]]`))
	if err := row.Add("k"); err != nil {
		t.Fatal(err)
	}
	page := inList(l)
	if got, want := string(page.MarshalHTML()), "<ul><li><b>a</b><i>x</i><i>y</i></li></ul>"; got != want {
		t.Errorf("MarshalHTML gave %q, want %q", got, want)
	}
	got, err := wire.Rendered(page)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"s":["<ul>","</ul>"],"0":{"s":["<li>","","</li>"],"k":{"0":{"0":{"s":0,"0":"a"},"1":{"s":1,"k":{"0":{"0":"x"},"1":{"0":"y"},"kc":2}}},"kc":1}},"p":{"0":["<b>","</b>"],"1":["<i>","</i>"]}}`
	if string(got) != want {
		t.Errorf("Rendered gave %s, want %s", got, want)
	}
}

// TestListDiff checks the diff of each pair of lists.
func TestListDiff(t *testing.T) {
	type testCase struct{ Name, Statics, Old, New, Diff string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/list-diff.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			change, _ := tree.Compare(inList(rows(t, c.Statics, c.Old)), inList(rows(t, c.Statics, c.New)))
			got, err := wire.Diff(change)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != c.Diff {
				t.Errorf("diff encoded %s, want %s", got, c.Diff)
			}
		})
	}
}

// TestListDiffNests checks a change nested in a row arrives under the row's slot.
func TestListDiffNests(t *testing.T) {
	page := func(text, item string) *tree.Tree {
		inner := tree.New([]string{"<b>", "</b>"})
		inner.Set(0, tree.Raw(text))
		l := tree.NewList([]string{"<li>", "", "</li>"})
		row := l.Row()
		row.Set(0, inner)
		row.Set(1, rows(t, `["<i>","</i>"]`, `[["x","x"],["y","`+item+`"]]`))
		if err := row.Add("k"); err != nil {
			t.Fatal(err)
		}
		return inList(l)
	}
	change, _ := tree.Compare(page("a", "y"), page("A", "Y"))
	got, err := wire.Diff(change)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"0":{"k":{"0":{"0":{"0":"A"},"1":{"k":{"1":{"0":"Y"},"kc":2}}},"kc":1}}}`; string(got) != want {
		t.Errorf("diff encoded %s, want %s", got, want)
	}
}
