// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import "slices"

// condSlot renders the first true if branch as a nested tree with its
// own statics, or the else branch when no condition holds.
type condSlot struct {
	branches []condBranch // the if and its else ifs, in order
	orElse   condBranch   // the else, or an empty branch without one
}

func newCondSlot(branches []condBranch, orElse condBranch) condSlot {
	return condSlot{branches: branches, orElse: orElse}
}

// condBranch holds a branch's condition, statics, slots and code blocks.
// An else branch has no condition.
type condBranch struct {
	excerpt // the condition as written, with any init statement
	statics []string
	slots   []slot
	codes   []codeBlock
}

func newCondBranch(cond excerpt, statics []string, slots []slot, codes []codeBlock) condBranch {
	return condBranch{excerpt: cond, statics: statics, slots: slots, codes: codes}
}

// source returns an empty excerpt because the cond slot itself binds no value.
func (s condSlot) source() excerpt { return excerpt{} }

// all returns every branch, with the else last.
func (s condSlot) all() []condBranch { return append(slices.Clone(s.branches), s.orElse) }

// typed returns a cond slot with types assigned to every branch's phx-value slots.
func (s condSlot) typed(arguments map[position]valueBinding) condSlot {
	branches := make([]condBranch, len(s.branches))
	for k, b := range s.branches {
		branches[k] = newCondBranch(b.excerpt, b.statics, typeSlots(b.slots, arguments), b.codes)
	}
	orElse := newCondBranch(s.orElse.excerpt, s.orElse.statics, typeSlots(s.orElse.slots, arguments), s.orElse.codes)
	return newCondSlot(branches, orElse)
}
