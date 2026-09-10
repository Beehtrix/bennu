// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree

import (
	"errors"
	"slices"
)

// Diff holds the dynamic slots that changed between two renders of one
// page, by slot index.
type Diff map[int]Change

// Change is a diff's value for a slot: the slot's new value, or a nested
// tree's own diff.
type Change interface {
	// AcceptChange calls the visitor's method for the change's kind.
	AcceptChange(v changeVisitor)
	change()
}

// changeVisitor has a method per kind of change.
type changeVisitor interface {
	VisitValue(d Dyn)
	VisitDiff(d Diff)
}

func (m Markup) AcceptChange(v changeVisitor) { v.VisitValue(m) }

func (Markup) change() {}

func (t *Tree) AcceptChange(v changeVisitor) { v.VisitValue(t) }

func (*Tree) change() {}

func (d Diff) AcceptChange(v changeVisitor) { v.VisitDiff(d) }

func (Diff) change() {}

// Compare returns the slots whose values changed from old to new. Both
// trees must have the same statics, nested trees included.
func Compare(old, new *Tree) (Diff, error) {
	if len(old.Dyns) != len(new.Dyns) || !slices.Equal(old.Statics, new.Statics) {
		return nil, errors.New("tree: statics changed between renders")
	}
	d := Diff{}
	for i, dyn := range new.Dyns {
		c := newComparer(old.Dyns[i])
		dyn.Accept(c)
		if c.err != nil {
			return nil, c.err
		}
		if c.change != nil {
			d[i] = c.change
		}
	}
	return d, nil
}

// comparer is the visitor finding a new value's change since old.
type comparer struct {
	old    Dyn
	change Change
	err    error
}

func newComparer(old Dyn) *comparer { return &comparer{old: old} }

func (c *comparer) VisitMarkup(m Markup) {
	if c.old != m {
		c.change = m
	}
}

func (c *comparer) VisitTree(t *Tree) {
	oldTree, ok := c.old.(*Tree)
	if !ok {
		c.change = t
		return
	}
	sub, err := Compare(oldTree, t)
	if err != nil {
		c.err = err
		return
	}
	if len(sub) > 0 {
		c.change = sub
	}
}
