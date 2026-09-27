// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package wire_test

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/bilus/live-templ/internal/testcases"
	"github.com/bilus/live-templ/tree"
	"github.com/bilus/live-templ/wire"
)

// build reads a tree from wire-shaped JSON, rows as arrays led by keys.
func build(t *testing.T, text string) *tree.Tree {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatal(err)
	}
	tr, ok := dyn(t, v).(*tree.Tree)
	if !ok {
		t.Fatal("the JSON is not a tree")
	}
	return tr
}

// dyn reads decoded JSON as a tree value, "k" marking a list.
func dyn(t *testing.T, v any) tree.Dyn {
	t.Helper()
	m, ok := v.(map[string]any)
	if !ok {
		return tree.Raw(v.(string))
	}
	statics := texts(t, m["s"])
	if rows, ok := m["k"].([]any); ok {
		l := tree.NewList(statics)
		for _, r := range rows {
			cells := r.([]any)
			row := l.Row()
			for i, c := range cells[1:] {
				row.Set(i, dyn(t, c))
			}
			if err := l.Add(cells[0], row); err != nil {
				t.Fatal(err)
			}
		}
		return l
	}
	tr := tree.New(statics)
	if m["r"] != nil {
		tr = tree.NewRoot(statics)
	}
	for i := range len(statics) - 1 {
		if c, ok := m[strconv.Itoa(i)]; ok {
			tr.Set(i, dyn(t, c))
		}
	}
	return tr
}

// texts reads a decoded JSON array of strings.
func texts(t *testing.T, v any) []string {
	t.Helper()
	items, ok := v.([]any)
	if !ok {
		t.Fatalf("%v is not an array of strings", v)
	}
	list := make([]string, len(items))
	for i, item := range items {
		list[i] = item.(string)
	}
	return list
}

// TestRenderedRowTemplates checks the payload of each page, with its row templates.
func TestRenderedRowTemplates(t *testing.T) {
	type testCase struct{ Name, Tree, Wire string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/row-templates.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			got, err := wire.Rendered(build(t, c.Tree))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != c.Wire {
				t.Errorf("Rendered gave %s, want %s", got, c.Wire)
			}
		})
	}
}

// TestDiffCarriesANewRowsTemplate checks a new row's statics go out as a row template.
func TestDiffCarriesANewRowsTemplate(t *testing.T) {
	old := build(t, `{"s":["<ul>","</ul>"],"0":{"s":["<li>","</li>"],"k":[["a",{"s":["<b>","</b>"],"0":"a"}]]}}`)
	next := build(t, `{"s":["<ul>","</ul>"],"0":{"s":["<li>","</li>"],"k":[["a",{"s":["<b>","</b>"],"0":"a"}],["b",{"s":["<b>","</b>"],"0":"b"}]]}}`)
	change, _ := tree.Compare(old, next)
	got, err := wire.Diff(change)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"0":{"k":{"1":{"0":{"s":0,"0":"b"}},"kc":2}},"p":{"0":["<b>","</b>"]}}`; string(got) != want {
		t.Errorf("diff encoded %s, want %s", got, want)
	}
}
