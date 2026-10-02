// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import "slices"

// condSlot renders the chosen branch as a nested tree with its own statics.
type condSlot struct {
	switched bool         // true for a switch
	header   excerpt      // the switch header, excluding the keyword
	branches []condBranch // the if and else ifs, or non-default cases, in order
	orElse   condBranch   // the else or default branch, empty when absent
}

func newCondSlot(branches []condBranch, orElse condBranch) condSlot {
	return condSlot{branches: branches, orElse: orElse}
}

func newSwitchSlot(header excerpt, cases []condBranch, orElse condBranch) condSlot {
	return condSlot{switched: true, header: header, branches: cases, orElse: orElse}
}

// condBranch holds a branch's condition, statics, slots and code blocks.
// An else branch and a default have no condition.
type condBranch struct {
	excerpt // the condition with any init statement, or the case's expressions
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
	if s.switched {
		return newSwitchSlot(s.header, branches, orElse)
	}
	return newCondSlot(branches, orElse)
}
