// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/live-templ/gosrc"
)

// fragment is an expression copied from the template, at its position
// there.
type fragment struct {
	text string
	at   position
}

func newFragment(text string, at parser.Position) fragment {
	return fragment{text: text, at: positionOf(at)}
}

func (f fragment) source() fragment { return f }

// slot is a dynamic of the tree: it writes itself into the tree rendering
// function, and comes from a fragment of the template.
type slot interface {
	source() fragment
	write(g *liveGenerator)
}

// textSlot renders an expression as text.
type textSlot struct{ fragment }

func newTextSlot(f fragment) textSlot { return textSlot{f} }

func (s textSlot) write(g *liveGenerator) {
	g.generate("tree.Text(")
	g.markTemplateSource(s.at, func() { g.generate("%s", s.text) })
	g.generate(")")
}

// argSlot renders a handler's argument inside live.Arg for the
// parameter's type, so the compiler checks the type.
type argSlot struct {
	fragment
	typ gosrc.TypeRef
}

func newArgSlot(f fragment, typ gosrc.TypeRef) argSlot { return argSlot{fragment: f, typ: typ} }

func (s argSlot) write(g *liveGenerator) {
	g.generate("tree.Text(live.Arg[%s](", s.typ.Text)
	g.markTemplateSource(s.at, func() { g.generate("%s", s.text) })
	g.generate("))")
}

// urlSlot renders a URL attribute's value through templ's sanitizer.
type urlSlot struct{ fragment }

func newURLSlot(f fragment) urlSlot { return urlSlot{f} }

func (s urlSlot) write(g *liveGenerator) {
	g.generate("tree.Text(live.URL(")
	g.markTemplateSource(s.at, func() { g.generate("%s", s.text) })
	g.generate("))")
}

// boolAttrSlot renders a boolean attribute, present when its expression
// holds.
type boolAttrSlot struct {
	fragment
	name string
}

func newBoolAttrSlot(f fragment, name string) boolAttrSlot {
	return boolAttrSlot{fragment: f, name: name}
}

func (s boolAttrSlot) write(g *liveGenerator) {
	g.generate("tree.If(")
	g.markTemplateSource(s.at, func() { g.generate("%s", s.text) })
	g.generate(", %q)", " "+s.name)
}

// position is a line and column in the template, counted from one.
type position struct{ line, col int }

// positionOf is the position of a templ parser position, which counts
// from zero.
func positionOf(at parser.Position) position {
	return position{line: int(at.Line) + 1, col: int(at.Col) + 1}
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
	slots := make([]slot, len(t.slots))
	for i, s := range t.slots {
		slots[i] = s
		b, ok := arguments[s.source().at]
		if !ok {
			continue
		}
		if b.value.expr != s.source() {
			panic(fmt.Sprintf("livegen: the slot at %v is not the phx-value expression bound there", s.source().at))
		}
		slots[i] = newArgSlot(b.value.expr, b.param.Type)
	}
	return slots, nil
}
