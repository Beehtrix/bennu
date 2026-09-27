// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"
	"regexp"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/live-templ/component"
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
	set(g *liveGenerator, tree string, i int)
}

// value is a slot whose Go expression writes itself.
type value interface{ write(g *liveGenerator) }

// textSlot renders an expression as text.
type textSlot struct{ excerpt }

func newTextSlot(f excerpt) textSlot { return textSlot{f} }

func (s textSlot) set(g *liveGenerator, tree string, i int) { setValue(g, tree, i, s) }

// argSlot renders a handler's argument inside live.Arg for the
// parameter's type, so the compiler checks the type.
type argSlot struct {
	excerpt
	typ gosrc.TypeRef
}

func newArgSlot(f excerpt, typ gosrc.TypeRef) argSlot { return argSlot{excerpt: f, typ: typ} }

func (s argSlot) set(g *liveGenerator, tree string, i int) { setValue(g, tree, i, s) }

// urlSlot renders a URL attribute's value through templ's sanitizer.
type urlSlot struct{ excerpt }

func newURLSlot(f excerpt) urlSlot { return urlSlot{f} }

func (s urlSlot) set(g *liveGenerator, tree string, i int) { setValue(g, tree, i, s) }

// boolAttrSlot renders a boolean attribute, present when its expression
// holds.
type boolAttrSlot struct {
	excerpt
	name string
}

func newBoolAttrSlot(f excerpt, name string) boolAttrSlot {
	return boolAttrSlot{excerpt: f, name: name}
}

func (s boolAttrSlot) set(g *liveGenerator, tree string, i int) { setValue(g, tree, i, s) }

// classSlot sets a class attribute's value and its style slot from one evaluation.
type classSlot struct {
	excerpt
	lv    string // the template's lv, the context of the render
	style int    // the index of the element's style slot
}

func newClassSlot(lv string, f excerpt, style int) classSlot {
	return classSlot{excerpt: f, lv: lv, style: style}
}

// scriptsSlot sets an element's script items and script attributes from one evaluation each.
type scriptsSlot struct {
	excerpt
	lv    string       // the template's lv, the context of the render
	calls []scriptCall // the element's script attributes, in order
}

func newScriptsSlot(lv string, first excerpt, calls []scriptCall) scriptsSlot {
	return scriptsSlot{excerpt: first, lv: lv, calls: calls}
}

// scriptCall is a script attribute's expression and the index of its slot.
type scriptCall struct {
	excerpt
	at int // the index of the attribute's slot
}

func newScriptCall(f excerpt, at int) scriptCall { return scriptCall{excerpt: f, at: at} }

// scriptAttrSlot holds a script attribute's dynamic for the element's scripts slot.
type scriptAttrSlot struct{ excerpt }

func newScriptAttrSlot(f excerpt) scriptAttrSlot { return scriptAttrSlot{f} }

// set writes nothing: the element's scripts slot sets this dynamic.
func (s scriptAttrSlot) set(*liveGenerator, string, int) {}

// styleAttrSlot renders a style attribute's value through templ's sanitizer.
type styleAttrSlot struct{ excerpt }

func newStyleAttrSlot(f excerpt) styleAttrSlot { return styleAttrSlot{f} }

// styleSlot holds the dynamic in front of an element for its CSS components' styles.
type styleSlot struct{ excerpt }

func newStyleSlot(classes excerpt) styleSlot { return styleSlot{classes} }

// set writes nothing: the element's class slot sets this dynamic.
func (s styleSlot) set(*liveGenerator, string, int) {}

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
	return typeSlots(t.slots, arguments), nil
}

// typeSlots replaces each phx-value slot with an argument slot, inside loops too.
func typeSlots(slots []slot, arguments map[position]valueBinding) []slot {
	typed := make([]slot, len(slots))
	for i, s := range slots {
		typed[i] = s
		if l, ok := s.(loopSlot); ok {
			l.slots = typeSlots(l.slots, arguments)
			typed[i] = l
			continue
		}
		b, ok := arguments[s.source().at]
		if !ok {
			continue
		}
		if b.value.expr != s.source() {
			panic(fmt.Sprintf("livegen: the slot at %v is not the phx-value expression bound there", s.source().at))
		}
		typed[i] = newArgSlot(b.value.expr, b.param.Type)
	}
	return typed
}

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

// plainSlot renders the markup of a plain templ call in the slot.
type plainSlot struct {
	excerpt
	lv string // the template's lv, the context of the render
}

func newPlainSlot(lv string, call excerpt) plainSlot {
	return plainSlot{excerpt: call, lv: lv}
}

// loopSlot renders a for loop: a row per element, from the body's own statics, slots and code blocks.
type loopSlot struct {
	excerpt          // the header, as written
	vars    []string // the loop's variables
	rangeOf string   // the ranged expression, or nothing for a three-clause loop
	statics []string
	slots   []slot
	codes   []codeBlock
}

func newLoopSlot(header excerpt, f gosrc.For, statics []string, slots []slot, codes []codeBlock) loopSlot {
	return loopSlot{excerpt: header, vars: f.Vars, rangeOf: f.Range, statics: statics, slots: slots, codes: codes}
}

// checkLoops rejects a loop over a map field, whose order changes on every render.
func checkLoops(t liveTempl, pkg gosrc.Package) error {
	state, err := t.stateParam()
	if err != nil {
		return nil // a template without a state has no fields to range over
	}
	return checkLoopSlots(t.slots, state, pkg)
}

// checkLoopSlots checks the loops among the slots, and the loops inside them.
func checkLoopSlots(slots []slot, state gosrc.Param, pkg gosrc.Package) error {
	for _, s := range slots {
		l, ok := s.(loopSlot)
		if !ok {
			continue
		}
		if typ, ok := fieldTypeOf(pkg, state, l.rangeOf); ok && strings.HasPrefix(typ.Text, "map[") {
			return fmt.Errorf("for %s: a range over a map visits it in a fresh order on every render, so range slices.Sorted(maps.Keys(%s)) instead", l.text, l.rangeOf)
		}
		if err := checkLoopSlots(l.slots, state, pkg); err != nil {
			return err
		}
	}
	return nil
}

// fieldTypeOf resolves the type of a path of fields from the state, b.A.B, through the scan.
func fieldTypeOf(pkg gosrc.Package, state gosrc.Param, expr string) (gosrc.TypeRef, bool) {
	p, err := gosrc.ParsePrimary(expr)
	if err != nil || p.Ptr || p.Name != state.Name || !fieldPath.MatchString(p.Rest) {
		return gosrc.TypeRef{}, false
	}
	typ, ok := pkg.Type(state.Type)
	var ref gosrc.TypeRef
	for _, name := range strings.Split(strings.TrimPrefix(p.Rest, "."), ".") {
		if !ok {
			return gosrc.TypeRef{}, false
		}
		f, found := typ.Field(name)
		if !found {
			return gosrc.TypeRef{}, false
		}
		ref = f.Type
		typ, ok = pkg.Type(ref)
	}
	return ref, true
}

// fieldPath matches the rest of a primary expression made of field selections only.
var fieldPath = regexp.MustCompile(`^(\.[A-Za-z_][A-Za-z0-9_]*)+$`)
