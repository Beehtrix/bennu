// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"
	"strconv"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/live-templ/fragment"
	"github.com/bilus/live-templ/gosrc"
)

// excerpt is an expression copied from the template, at its position
// there.
type excerpt struct {
	text string
	at   position
}

func newExcerpt(text string, at parser.Position) excerpt {
	return excerpt{text: text, at: positionOf(at)}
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
	set(g *liveGenerator, sc *gensym, tree string, i int)
}

// value is a slot whose Go expression writes itself.
type value interface{ write(g *liveGenerator) }

// setValue writes the statement that sets slot i to a value.
func setValue(g *liveGenerator, tree string, i int, v value) {
	g.generate("\t%s.Set(%d, ", tree, i)
	v.write(g)
	g.generate(")\n")
}

// textSlot renders an expression as text.
type textSlot struct{ excerpt }

func newTextSlot(f excerpt) textSlot { return textSlot{f} }

func (s textSlot) set(g *liveGenerator, _ *gensym, tree string, i int) { setValue(g, tree, i, s) }

func (s textSlot) write(g *liveGenerator) {
	g.generate("tree.Text(")
	g.markTemplateSource(s.at, func() { g.generate("%s", s.text) })
	g.generate(")")
}

// argSlot renders a handler's argument inside live.Arg for the
// parameter's type, so the compiler checks the type.
type argSlot struct {
	excerpt
	typ gosrc.TypeRef
}

func newArgSlot(f excerpt, typ gosrc.TypeRef) argSlot { return argSlot{excerpt: f, typ: typ} }

func (s argSlot) set(g *liveGenerator, _ *gensym, tree string, i int) { setValue(g, tree, i, s) }

func (s argSlot) write(g *liveGenerator) {
	g.generate("tree.Text(live.Arg[%s](", s.typ.Text)
	g.markTemplateSource(s.at, func() { g.generate("%s", s.text) })
	g.generate("))")
}

// urlSlot renders a URL attribute's value through templ's sanitizer.
type urlSlot struct{ excerpt }

func newURLSlot(f excerpt) urlSlot { return urlSlot{f} }

func (s urlSlot) set(g *liveGenerator, _ *gensym, tree string, i int) { setValue(g, tree, i, s) }

func (s urlSlot) write(g *liveGenerator) {
	g.generate("tree.Text(live.URL(")
	g.markTemplateSource(s.at, func() { g.generate("%s", s.text) })
	g.generate("))")
}

// boolAttrSlot renders a boolean attribute, present when its expression
// holds.
type boolAttrSlot struct {
	excerpt
	name string
}

func newBoolAttrSlot(f excerpt, name string) boolAttrSlot {
	return boolAttrSlot{excerpt: f, name: name}
}

func (s boolAttrSlot) set(g *liveGenerator, _ *gensym, tree string, i int) { setValue(g, tree, i, s) }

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

// componentSlot renders another template's tree in the slot, and names
// the instance.
type componentSlot struct {
	excerpt
	callee string
	id     string
	state  string
}

func newComponentSlot(callee, id, state string, args excerpt) componentSlot {
	return componentSlot{excerpt: args, callee: callee, id: id, state: state}
}

var setComponentSlot = fragments.MustFragment("setComponentSlot")

func (s componentSlot) set(g *liveGenerator, sc *gensym, tree string, i int) {
	g.render(setComponentSlot, fragment.Args{
		"_child": sc.fresh("child"),
		"_err":   sc.fresh("err"),
		"_fn":    renderTreeFuncName(s.callee),
		"_args":  g.marked(s.excerpt),
		"_tree":  tree,
		"_i":     strconv.Itoa(i),
	})
	g.generate("\n")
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
