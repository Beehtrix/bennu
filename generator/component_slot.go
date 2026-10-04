// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"github.com/bilus/live-templ/live"
)

// componentSlot renders another template's tree in the slot, and names
// the component.
type componentSlot struct {
	excerpt
	callee   string
	id       live.ComponentID
	key      string // an id from an expression, as Go source: "#" + b.Key
	state    string
	children bool        // the call passes children
	rowName  string      // the row id's name for a call in a row: Items
	loops    []loopScope // the loops around a call in a row, the outermost first
}

func newComponentSlot(callee string, id live.ComponentID, key, state string, children bool, args excerpt) componentSlot {
	return componentSlot{excerpt: args, callee: callee, id: id, key: key, state: state, children: children}
}

// newRowComponentSlot returns the slot of a call in a row, under its row id.
func newRowComponentSlot(callee, rowName string, loops []loopScope, state string, children bool, args excerpt) componentSlot {
	return componentSlot{excerpt: args, callee: callee, rowName: rowName, loops: loops, state: state, children: children}
}

// componentSlots lists the template's component calls in tree order, the rows' included.
func componentSlots(slots []slot) []componentSlot {
	var calls []componentSlot
	for _, s := range slots {
		switch s := s.(type) {
		case componentSlot:
			calls = append(calls, s)
		case loopSlot:
			calls = append(calls, componentSlots(s.slots)...)
		case rootSlot:
			calls = append(calls, componentSlots(s.slots)...)
		case condSlot:
			for _, b := range s.all() {
				calls = append(calls, componentSlots(b.slots)...)
			}
		}
	}
	return calls
}
