// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree

import (
	"errors"
	"fmt"
	"iter"
	"slices"
	"strconv"
)

// List is a loop's slot value: keyed rows over one set of statics.
type List struct {
	statics []string
	rows    []*Tree
	keys    []string
	stream  *StreamOps // the operations of a streamed list, nil for a keyed loop
	set     *Keys
}

// NewList creates an empty list of rows over the statics.
func NewList(statics []string) *List { return &List{statics: statics} }

// NewStreamList creates an empty list with the given statics and stream operations.
func NewStreamList(statics []string, s *StreamOps) *List {
	return &List{statics: statics, stream: s}
}

// Statics returns the statics shared by all rows.
func (l *List) Statics() []string { return l.statics }

// Len returns the number of rows.
func (l *List) Len() int { return len(l.rows) }

// Rows yields row positions and trees in insertion order.
func (l *List) Rows() iter.Seq2[int, *Tree] { return slices.All(l.rows) }

// StreamOps returns the stream operations, or nil for a keyed loop.
func (l *List) Stream() *StreamOps { return l.stream }

// Row creates a row over the list's statics, for the row's Add.
func (l *List) Row() *Row { return newRow(l) }

// add appends a row's tree under its key, and rejects a repeated key.
func (l *List) add(key any, row *Tree) error {
	if l.set == nil {
		l.set = NewKeys()
	}
	k := keyText(key)
	if err := l.set.add(k); err != nil {
		return err
	}
	l.rows = append(l.rows, row)
	l.keys = append(l.keys, k)
	return nil
}

// keyText formats a key like fmt.Sprint, with direct conversions for
// string and int keys.
func keyText(key any) string {
	switch k := key.(type) {
	case string:
		return k
	case int:
		return strconv.Itoa(k)
	}
	return fmt.Sprint(key)
}

// Row is a row of one list, holding a tree over the list's statics.
type Row struct {
	tree  *Tree
	list  *List
	added bool
}

func newRow(l *List) *Row { return &Row{tree: New(l.statics), list: l} }

// Set stores v in the row's slot i through Tree.Set.
func (r *Row) Set(i int, v Dyn) { r.tree.Set(i, v) }

// Add appends the row to its list under the key, once.
func (r *Row) Add(key any) error {
	if r.added {
		return errors.New("tree: the row is in its list already")
	}
	if err := r.list.add(key, r.tree); err != nil {
		return err
	}
	r.added = true
	return nil
}

// Keys is the set of a list's keys, which rejects a repeat.
type Keys struct{ seen map[string]bool }

// NewKeys creates an empty set of keys.
func NewKeys() *Keys { return &Keys{seen: map[string]bool{}} }

// Add records a key, as text, and fails on a repeated key.
func (k *Keys) Add(key any) error { return k.add(fmt.Sprint(key)) }

func (k *Keys) add(text string) error {
	if k.seen[text] {
		return fmt.Errorf("tree: two rows have the key %q", text)
	}
	k.seen[text] = true
	return nil
}

func (l *List) Accept(v visitor) { v.VisitList(l) }

func (*List) dyn() {}

func (l *List) AcceptChange(v changeVisitor) { v.VisitValue(l) }

func (*List) change() {}

// ListDiff is a list's change by position, with moves and the count.
type ListDiff struct {
	Rows   map[int]Change
	Moves  map[int]int // a moved row's old position, by its new one
	Count  int
	Stream *StreamOps // the operations of a streamed list, nil for a keyed loop
}

func (d ListDiff) AcceptChange(v changeVisitor) { v.VisitListDiff(d) }

func (ListDiff) change() {}

// compareLists finds the rows that changed, moved or arrived, by key.
func compareLists(old, new *List) (Change, bool) {
	if new.stream != nil {
		return streamDiff(new)
	}
	at := map[string]int{}
	for j, k := range old.keys {
		at[k] = j
	}
	d := ListDiff{Rows: map[int]Change{}, Moves: map[int]int{}, Count: len(new.rows)}
	for i, row := range new.rows {
		j, found := at[new.keys[i]]
		if !found {
			d.Rows[i] = row
			continue
		}
		if j != i {
			d.Moves[i] = j
		}
		if sub, changed := Compare(old.rows[j], row); changed {
			d.Rows[i] = sub
		}
	}
	if len(d.Rows) == 0 && len(d.Moves) == 0 && len(new.rows) == len(old.rows) {
		return nil, false
	}
	return d, true
}
