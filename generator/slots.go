// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/live-templ/gosrc"
)

// slot is a rendered expression at its place in the template.
type slot struct {
	expr string
	pos  position
	typ  gosrc.TypeRef
}

// newSlot is the slot for an expression at a templ parser position.
func newSlot(expr string, at parser.Position) slot {
	return slot{expr: expr, pos: positionOf(at)}
}

// withType is the slot as a handler's argument of the parameter's type.
func (s slot) withType(typ gosrc.TypeRef) slot {
	s.typ = typ
	return s
}

// typed reports whether the slot is a handler's argument.
func (s slot) typed() bool { return s.typ.Name != "" }

// position is a line and column in the template, counted from one.
type position struct{ line, col int }

// positionOf is the position of a templ parser position, which counts
// from zero.
func positionOf(at parser.Position) position {
	return position{line: int(at.Line) + 1, col: int(at.Col) + 1}
}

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
