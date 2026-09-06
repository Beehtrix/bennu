// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"errors"
	"fmt"
	"path"
	"reflect"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/live-templ/gosrc"
	"github.com/bilus/live-templ/live"
)

// liveTempl represents a single live template.
type liveTempl struct {
	name    string
	params  []gosrc.Param
	statics []string
	slots   []slot
	sources []sourceElement
}

// parseLiveTemplate parses a single templ template AST into a live template.
func parseLiveTemplate(t *parser.HTMLTemplate) (templ liveTempl, err error) {
	name, list, ok := strings.Cut(t.Expression.Value, "(")
	if !ok {
		return templ, fmt.Errorf("template %q: no parameter list", t.Expression.Value)
	}
	templ.name = name
	if templ.params, err = gosrc.ParseParams(strings.TrimSuffix(list, ")")); err != nil {
		return templ, fmt.Errorf("template %s: %w", name, err)
	}
	if !leadsWithCtx(templ.params) {
		return templ, fmt.Errorf("template %s: the first parameter must be live.Ctx", name)
	}
	var m markupParser
	if err := m.parse(t.Children, nil); err != nil {
		return templ, fmt.Errorf("template %s: %w", templ.name, err)
	}
	templ.statics, templ.slots, templ.sources = m.done()

	return templ, nil
}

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

// ctxType is live.Ctx.
var ctxType = gosrc.TypeRef{
	Text: fmt.Sprintf("%s.%s", livePkgName, ctxTypeName),
	Pkg:  livePkgName,
	Name: ctxTypeName,
}

var (
	livePkgName = path.Base(reflect.TypeOf(live.App{}).PkgPath())
	ctxTypeName = reflect.TypeOf(live.Ctx{}).Name()
)

// leadsWithCtx reports whether a parameter list starts with a live.Ctx.
func leadsWithCtx(params []gosrc.Param) bool {
	return len(params) > 0 && params[0].Type == ctxType
}

// markupParser parses template markup into statics, slots and source
// elements.
type markupParser struct {
	statics []string
	slots   []slot
	sources []sourceElement
	cur     strings.Builder
}

func (mp *markupParser) append(s string) { mp.cur.WriteString(s) }

// openSlot opens a slot for the expression at a position and returns
// it.
func (mp *markupParser) openSlot(expr string, at parser.Position) slot {
	mp.statics = append(mp.statics, mp.cur.String())
	mp.cur.Reset()
	s := newSlot(expr, at)
	mp.slots = append(mp.slots, s)
	return s
}

// done closes the last static and returns the parse.
func (mp *markupParser) done() ([]string, []slot, []sourceElement) {
	return append(mp.statics, mp.cur.String()), mp.slots, mp.sources
}

// parse consumes nodes into the statics and rejects unsupported kinds.
func (mp *markupParser) parse(nodes []parser.Node, next parser.Node) error {
	for i, n := range nodes {
		after := next
		if i+1 < len(nodes) {
			after = nodes[i+1]
		}
		switch n := n.(type) {
		case *parser.Element:
			mp.append("<" + n.Name)
			el, err := mp.consumeAttrs(n)
			if err != nil {
				return err
			}
			if len(el.targets) > 0 {
				mp.sources = append(mp.sources, el)
			}
			mp.append(">")
			if n.IsVoidElement() {
				break // void elements have no closing tag, and templ writes none
			}
			if err := mp.parse(n.Children, nil); err != nil {
				return err
			}
			mp.append("</" + n.Name + ">")
		case *parser.Text:
			mp.append(n.Value)
		case *parser.StringExpression:
			mp.openSlot(n.Expression.Value, n.Expression.Range.From)
		case *parser.Whitespace:
			continue
		default:
			return fmt.Errorf("%T is not supported yet", n)
		}
		mp.consumeTrailingSpace(n, after)
	}
	return nil
}

// consumeTrailingSpace writes the one space templ writes between two
// inline nodes.
func (mp *markupParser) consumeTrailingSpace(n, after parser.Node) {
	if !inlineOrText(n) || !inlineOrText(after) {
		return
	}
	if w, ok := n.(parser.WhitespaceTrailer); ok && w.Trailing() != parser.SpaceNone {
		mp.append(" ")
	}
}

// inlineOrText reports whether a node renders inline, templ's test for
// a surviving space.
func inlineOrText(n parser.Node) bool {
	switch n := n.(type) {
	case *parser.Element:
		return !n.IsBlockElement()
	case *parser.Text, *parser.StringExpression:
		return true
	}
	return false
}

// consumeAttrs consumes an element's attributes and returns it as a
// source element.
func (mp *markupParser) consumeAttrs(e *parser.Element) (sourceElement, error) {
	el := newSourceElement(e.Name)
	for _, a := range e.Attributes {
		switch a := a.(type) {
		case *parser.ConstantAttribute:
			mp.append(" " + a.Key.String() + `="` + a.Value + `"`)
			if key, ok := strings.CutPrefix(a.Key.String(), "phx-value-"); ok {
				el.values[key] = phxLiteral(a.Value)
			}
		case *parser.ExpressionAttribute:
			if key, ok := strings.CutPrefix(a.Key.String(), "phx-value-"); ok {
				mp.append(" " + a.Key.String() + `="`)
				el.values[key] = phxExpression(mp.openSlot(a.Expression.Value, a.Expression.Range.From))
				mp.append(`"`)
				continue
			}
			ref, err := handlerRefOf(a.Expression.Value)
			if err != nil {
				return el, fmt.Errorf("<%s> %s: %w", e.Name, a.Key.String(), err)
			}
			el.targets = append(el.targets, ref)
			mp.append(" " + a.Key.String() + `="` + ref.method + `"`)
		default:
			return el, fmt.Errorf("<%s>: %T is not supported yet", e.Name, a)
		}
	}
	return el, nil
}

// stateParam is the template's state parameter, the one after lv.
func (t liveTempl) stateParam() (gosrc.Param, error) {
	if len(t.params) < 2 {
		return gosrc.Param{}, errors.New("handlers need a state parameter after lv")
	}
	state := t.params[1]
	if !state.Type.Pointer || state.Type.Pkg != "" || state.Type.Name == "" {
		return gosrc.Param{}, errors.New("the state parameter must be a pointer to a type of this package")
	}
	return state, nil
}
