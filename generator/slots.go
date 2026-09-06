// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"

	"github.com/bilus/live-templ/gosrc"
)

// typeSlots is the template's slots with a parameter type on each
// argument slot.
func typeSlots(t liveTempl, pkg gosrc.Package) ([]slot, error) {
	arguments := map[position]valueBinding{}
	if len(t.sources) > 0 {
		bindings, err := collectValueBindings(t, pkg)
		if err != nil {
			return nil, err
		}
		for _, b := range bindings {
			if !b.value.dynamic {
				continue
			}
			if prev, ok := arguments[b.value.slot.pos]; ok && prev.param.Type != b.param.Type {
				return nil, fmt.Errorf("<%s phx-value-%s={ %s }>: %s wants %s, %s wants %s", b.element, b.param.Name, b.value.slot.expr, prev.method, prev.param.Type.Text, b.method, b.param.Type.Text)
			}
			arguments[b.value.slot.pos] = b
		}
	}
	slots := make([]slot, len(t.slots))
	for i, s := range t.slots {
		slots[i] = s
		if b, ok := arguments[s.pos]; ok {
			slots[i] = s.withType(b.param.Type)
		}
	}
	return slots, nil
}
