// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree

import (
	"fmt"
	"slices"
)

// List is a loop's slot value: keyed rows over one set of statics.
type List struct {
	Statics []string
	Rows    []*Tree
	Keys    []string
}

// NewList creates an empty list of rows over the statics.
func NewList(statics []string) *List { return &List{Statics: statics} }

// Row creates a row over the list's statics, for Add.
func (l *List) Row() *Tree { return New(l.Statics) }

// Add appends a row under its key, and rejects a repeated key.
func (l *List) Add(key any, row *Tree) error {
	if !slices.Equal(row.Statics, l.Statics) {
		panic("tree: Add: the row's statics are not the list's")
	}
	k := fmt.Sprint(key)
	if slices.Contains(l.Keys, k) {
		return fmt.Errorf("tree: two rows have the key %q", k)
	}
	l.Rows = append(l.Rows, row)
	l.Keys = append(l.Keys, k)
	return nil
}

func (l *List) Accept(v visitor) { v.VisitList(l) }

func (*List) dyn() {}

func (l *List) AcceptChange(v changeVisitor) { v.VisitValue(l) }

func (*List) change() {}

// ListDiff is a list's change by position, with moves and the count.
type ListDiff struct {
	Rows  map[int]Change
	Moves map[int]int // a moved row's old position, by its new one
	Count int
}

func (d ListDiff) AcceptChange(v changeVisitor) { v.VisitListDiff(d) }

func (ListDiff) change() {}

// compareLists finds the rows that changed, moved or arrived, by key.
func compareLists(old, new *List) (Change, bool) {
	at := map[string]int{}
	for j, k := range old.Keys {
		at[k] = j
	}
	d := ListDiff{Rows: map[int]Change{}, Moves: map[int]int{}, Count: len(new.Rows)}
	for i, row := range new.Rows {
		j, found := at[new.Keys[i]]
		if !found {
			d.Rows[i] = row
			continue
		}
		if j != i {
			d.Moves[i] = j
		}
		if sub, changed := Compare(old.Rows[j], row); changed {
			d.Rows[i] = sub
		}
	}
	if len(d.Rows) == 0 && len(d.Moves) == 0 && len(new.Rows) == len(old.Rows) {
		return nil, false
	}
	return d, true
}
