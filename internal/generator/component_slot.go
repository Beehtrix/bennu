// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"github.com/bilus/bennu"
)

// componentSlot renders another template's tree in the slot, and names
// the component.
type componentSlot struct {
	excerpt
	callee   string
	id       bennu.ComponentID
	key      string // an id from an expression, as Go source: lv.WithField("Left").WithID(b.Key)
	state    string
	children bool        // the call passes children
	row      string      // the row's chain of With calls, for a call in a row
	loops    []loopScope // the loops around a call in a row, the outermost first
}

func newComponentSlot(callee string, id bennu.ComponentID, key, state string, children bool, args excerpt) componentSlot {
	return componentSlot{excerpt: args, callee: callee, id: id, key: key, state: state, children: children}
}

// newRowComponentSlot returns the slot of a call in a row, under its row id.
func newRowComponentSlot(callee, row string, loops []loopScope, state string, children bool, args excerpt) componentSlot {
	return componentSlot{excerpt: args, callee: callee, row: row, loops: loops, state: state, children: children}
}

// componentSlots lists the template's component calls in tree order, the rows' included.
func componentSlots(slots []slot) []componentSlot {
	var calls []componentSlot
	for _, s := range slots {
		if c, ok := s.(componentSlot); ok {
			calls = append(calls, c)
		}
		for _, nested := range nestedSlots(s) {
			calls = append(calls, componentSlots(nested)...)
		}
	}
	return calls
}

// nestedSlots returns the slot lists inside a loop, a root or a conditional slot.
func nestedSlots(s slot) [][]slot {
	switch s := s.(type) {
	case loopSlot:
		return [][]slot{s.slots}
	case rootSlot:
		return [][]slot{s.slots}
	case condSlot:
		var lists [][]slot
		for _, b := range s.all() {
			lists = append(lists, b.slots)
		}
		return lists
	}
	return nil
}
