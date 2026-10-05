// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/gosrc"
)

// excerpt is an expression copied from the template, at its position
// there.
type excerpt struct {
	text string
	at   position
}

func newExcerpt(text string, at position) excerpt {
	return excerpt{text: text, at: at}
}

// excerptOf is a parsed expression's excerpt.
func excerptOf(e parser.Expression) excerpt {
	return newExcerpt(e.Value, e.Range.From)
}

func (f excerpt) source() excerpt { return f }

// slot is a dynamic of the tree: it writes the statement that sets it in
// the tree rendering function, and comes from a excerpt of the template.
type slot interface {
	source() excerpt
	set(g *liveGenerator, tree string, i int)
}

// value is a slot whose Go expression writes itself.
type value interface{ write(g *liveGenerator) }

// position is a place in the template, as templ's parser counts it, from zero.
type position = parser.Position

// lineCol writes a position as line:col, counted from one, for an error.
func lineCol(at position) string {
	return fmt.Sprintf("%d:%d", at.Line+1, at.Col+1)
}

// typedArgSlots is the template's slots, in tree order, with an argument slot
// in the place of each that a handler takes as an argument. A slot fed to
// parameters of two types is rejected. A slot at a bound position that is
// not that phx-value expression is a generator bug, and a panic.
func typedArgSlots(t liveTempl, pkg gosrc.Package) ([]slot, error) {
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
			if prev, ok := arguments[b.value.expr.at]; ok && prev.param.Type != b.param.Type {
				return nil, fmt.Errorf("<%s phx-value-%s={ %s }>: %s wants %s, %s wants %s", b.element, b.param.Name, b.value.expr.text, prev.method, prev.param.Type.Text, b.method, b.param.Type.Text)
			}
			arguments[b.value.expr.at] = b
		}
	}
	return typeSlots(t.slots, arguments), nil
}

// typeSlots replaces each phx-value slot with an argument slot, inside loops too.
func typeSlots(slots []slot, arguments map[position]valueBinding) []slot {
	typed := make([]slot, len(slots))
	for i, s := range slots {
		typed[i] = s
		switch nested := s.(type) {
		case loopSlot:
			nested.slots = typeSlots(nested.slots, arguments)
			typed[i] = nested
			continue
		case rootSlot:
			nested.slots = typeSlots(nested.slots, arguments)
			typed[i] = nested
			continue
		case condSlot:
			typed[i] = nested.typed(arguments)
			continue
		}
		b, ok := arguments[s.source().at]
		if !ok {
			continue
		}
		if b.value.expr != s.source() {
			panic(fmt.Sprintf("bennu: the slot at %v is not the phx-value expression bound there", s.source().at))
		}
		typed[i] = newArgSlot(b.value.expr, b.param.Type)
	}
	return typed
}
