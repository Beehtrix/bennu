// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree

import "slices"

// List is a loop's slot value: rows over one set of statics.
type List struct {
	Statics []string
	Rows    []*Tree
}

// NewList creates an empty list of rows over the statics.
func NewList(statics []string) *List { return &List{Statics: statics} }

// Row creates a row over the list's statics, for Add.
func (l *List) Row() *Tree { return New(l.Statics) }

// Add appends a row, and panics on a row over other statics.
func (l *List) Add(row *Tree) {
	if !slices.Equal(row.Statics, l.Statics) {
		panic("tree: Add: the row's statics are not the list's")
	}
	l.Rows = append(l.Rows, row)
}

func (l *List) Accept(v visitor) { v.VisitList(l) }

func (*List) dyn() {}

func (l *List) AcceptChange(v changeVisitor) { v.VisitValue(l) }

func (*List) change() {}

// ListDiff is a list's change by position, with the new count.
type ListDiff struct {
	Rows  map[int]Change
	Count int
}

func (d ListDiff) AcceptChange(v changeVisitor) { v.VisitListDiff(d) }

func (ListDiff) change() {}

// compareLists finds the rows that changed or arrived, by position.
func compareLists(old, new *List) (Change, bool) {
	rows := map[int]Change{}
	for i, row := range new.Rows {
		if i >= len(old.Rows) {
			rows[i] = row
			continue
		}
		if sub, changed := Compare(old.Rows[i], row); changed {
			rows[i] = sub
		}
	}
	if len(rows) == 0 && len(new.Rows) == len(old.Rows) {
		return nil, false
	}
	return ListDiff{Rows: rows, Count: len(new.Rows)}, true
}
