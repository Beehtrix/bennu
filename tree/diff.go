// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree

import "slices"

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
	VisitListDiff(d ListDiff)
}

func (m Markup) AcceptChange(v changeVisitor) { v.VisitValue(m) }

func (Markup) change() {}

func (t *Tree) AcceptChange(v changeVisitor) { v.VisitValue(t) }

func (*Tree) change() {}

func (d Diff) AcceptChange(v changeVisitor) { v.VisitDiff(d) }

func (Diff) change() {}

// Compare returns what changed from old to new: the changed slots, or the
// whole tree when its statics changed, and whether anything did.
func Compare(old, new *Tree) (Change, bool) {
	if len(old.Dyns) != len(new.Dyns) || !slices.Equal(old.Statics, new.Statics) {
		return new, true
	}
	var d Diff     // allocate at the first change; most trees have none
	var c comparer // reuse one comparer across all slots
	for i, dyn := range new.Dyns {
		c = newComparer(old.Dyns[i])
		dyn.Accept(&c)
		if c.change == nil {
			continue
		}
		if d == nil {
			d = Diff{}
		}
		d[i] = c.change
	}
	return d, d != nil
}

// comparer is the visitor finding a new value's change since old.
type comparer struct {
	old    Dyn
	change Change
}

func newComparer(old Dyn) comparer { return comparer{old: old} }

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
	if sub, changed := Compare(oldTree, t); changed {
		c.change = sub
	}
}

// VisitList compares rows by position, or takes a list over other statics whole.
func (c *comparer) VisitList(l *List) {
	old, ok := c.old.(*List)
	if !ok || !slices.Equal(old.Statics, l.Statics) {
		c.change = l
		return
	}
	if sub, changed := compareLists(old, l); changed {
		c.change = sub
	}
}
