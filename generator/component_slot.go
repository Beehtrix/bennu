// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"github.com/bilus/live-templ/component"
)

// componentSlot renders another template's tree in the slot, and names
// the component.
type componentSlot struct {
	excerpt
	callee   string
	id       component.ID
	key      string // an id from an expression, as Go source: "#" + b.Key
	state    string
	children bool // the call passes children
}

func newComponentSlot(callee string, id component.ID, key, state string, children bool, args excerpt) componentSlot {
	return componentSlot{excerpt: args, callee: callee, id: id, key: key, state: state, children: children}
}

// componentSlots is the template's component calls, in tree order.
func componentSlots(slots []slot) []componentSlot {
	var calls []componentSlot
	for _, s := range slots {
		if c, ok := s.(componentSlot); ok {
			calls = append(calls, c)
		}
	}
	return calls
}
