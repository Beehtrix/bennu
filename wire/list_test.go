// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package wire_test

import (
	"encoding/json"
	"testing"

	"github.com/bilus/live-templ/internal/testcases"
	"github.com/bilus/live-templ/tree"
	"github.com/bilus/live-templ/wire"
)

// rows builds a list from the statics and the rows' markups, both as JSON.
func rows(t *testing.T, statics, rows string) *tree.List {
	t.Helper()
	var s []string
	var r [][]string
	if err := json.Unmarshal([]byte(statics), &s); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(rows), &r); err != nil {
		t.Fatal(err)
	}
	l := tree.NewList(s)
	for _, dyns := range r {
		row := l.Row()
		for i, d := range dyns {
			row.Set(i, tree.Raw(d))
		}
		l.Add(row)
	}
	return l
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

// TestListNestsOnTheWire checks nested values in a row nest under the row's slot.
func TestListNestsOnTheWire(t *testing.T) {
	inner := tree.New([]string{"<b>", "</b>"})
	inner.Set(0, tree.Raw("a"))
	l := tree.NewList([]string{"<li>", "", "</li>"})
	row := l.Row()
	row.Set(0, inner)
	row.Set(1, rows(t, `["<i>","</i>"]`, `[["x"],["y"]]`))
	l.Add(row)
	page := inList(l)
	if got, want := string(page.MarshalHTML()), "<ul><li><b>a</b><i>x</i><i>y</i></li></ul>"; got != want {
		t.Errorf("MarshalHTML gave %q, want %q", got, want)
	}
	got, err := wire.Rendered(page)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"s":["<ul>","</ul>"],"0":{"s":["<li>","","</li>"],"k":{"0":{"0":{"s":["<b>","</b>"],"0":"a"},"1":{"s":["<i>","</i>"],"k":{"0":{"0":"x"},"1":{"0":"y"},"kc":2}}},"kc":1}}}`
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
		row.Set(1, rows(t, `["<i>","</i>"]`, `[["x"],["`+item+`"]]`))
		l.Add(row)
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
