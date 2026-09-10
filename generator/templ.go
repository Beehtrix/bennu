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
	m := newMarkupParser(templ.params[0].Name)
	if err := m.parse(t.Children, nil); err != nil {
		return templ, fmt.Errorf("template %s: %w", templ.name, err)
	}
	templ.statics, templ.slots, templ.sources = m.done()

	return templ, nil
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
	// ctx is the name of the template's ctx parameter.
	ctx     string
	statics []string
	slots   []slot
	sources []sourceElement
	cur     strings.Builder
}

// newMarkupParser is a parser for a template whose ctx parameter is ctx.
func newMarkupParser(ctx string) markupParser { return markupParser{ctx: ctx} }

func (mp *markupParser) append(s string) { mp.cur.WriteString(s) }

// openSlot closes the current static and adds the slot after it.
func (mp *markupParser) openSlot(s slot) {
	mp.statics = append(mp.statics, mp.cur.String())
	mp.cur.Reset()
	mp.slots = append(mp.slots, s)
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
			mp.openSlot(newTextSlot(fragmentOf(n.Expression)))
		case *parser.TemplElementExpression:
			if err := mp.consumeComponentCall(n); err != nil {
				return err
			}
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

// consumeAttrs reads an element's attributes into the current static and
// returns the element as a source element.
func (mp *markupParser) consumeAttrs(e *parser.Element) (sourceElement, error) {
	el := newSourceElement(e.Name)
	for _, a := range e.Attributes {
		switch a := a.(type) {
		case *parser.ConstantAttribute:
			mp.append(" " + a.Key.String() + `="` + a.Value + `"`)
			if key, ok := strings.CutPrefix(a.Key.String(), "phx-value-"); ok {
				el.values[key] = phxLiteral(a.Value)
			}
		case *parser.BoolConstantAttribute:
			mp.append(" " + a.Key.String())
		case *parser.BoolExpressionAttribute:
			mp.openSlot(newBoolAttrSlot(fragmentOf(a.Expression), a.Key.String()))
		case *parser.ExpressionAttribute:
			key := a.Key.String()
			f := fragmentOf(a.Expression)
			switch {
			case strings.HasPrefix(key, "phx-value-"):
				mp.openAttrSlot(key, newTextSlot(f))
				el.values[strings.TrimPrefix(key, "phx-value-")] = phxExpression(f)
			case strings.HasPrefix(key, "phx-"):
				ref, err := handlerRefOf(a.Expression.Value, mp.ctx)
				if err != nil {
					return el, fmt.Errorf("<%s> %s: %w", e.Name, key, err)
				}
				el.targets = append(el.targets, ref)
				mp.openAttrSlot(key, newTextSlot(f))
			case isScriptAttribute(key) || key == "style":
				return el, fmt.Errorf("<%s> %s: an expression is not supported yet", e.Name, key)
			case isURLAttribute(e.Name, key):
				mp.openAttrSlot(key, newURLSlot(f))
			default:
				mp.openAttrSlot(key, newTextSlot(f))
			}
		default:
			return el, fmt.Errorf("<%s>: %T is not supported yet", e.Name, a)
		}
	}
	return el, nil
}

// openAttrSlot writes an attribute whose value is a slot, inside its quotes.
func (mp *markupParser) openAttrSlot(key string, s slot) {
	mp.append(" " + key + `="`)
	mp.openSlot(s)
	mp.append(`"`)
}

// isScriptAttribute reports whether templ renders the attribute's
// expression as a script, by the same rule templ uses.
func isScriptAttribute(name string) bool {
	return strings.HasPrefix(name, "on") || strings.HasPrefix(name, "hx-on:")
}

// isURLAttribute reports whether templ sanitizes the attribute as a URL:
// href on a link, action on a form, data on an object.
func isURLAttribute(element, name string) bool {
	switch element {
	case "a", "link":
		return name == "href"
	case "form":
		return name == "action"
	case "object":
		return name == "data"
	}
	return false
}

// stateParam is the template's state parameter, the one after lv.
func (t liveTempl) stateParam() (gosrc.Param, error) {
	if len(t.params) < 2 {
		return gosrc.Param{}, errors.New("handlers and component calls need a state parameter after lv")
	}
	state := t.params[1]
	if !state.Type.Pointer || state.Type.Pkg != "" || state.Type.Name == "" {
		return gosrc.Param{}, errors.New("the state parameter must be a pointer to a type of this package")
	}
	return state, nil
}
