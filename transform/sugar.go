// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/a-h/templ/parser/v2/visitor"
	"github.com/bilus/live-templ/gosrc"
	"github.com/bilus/live-templ/templsrc"
)

// Sugar returns the transform that writes lv into handlers and ids into live calls.
func Sugar() Transform {
	return newTransform("sugar", func(tf *parser.TemplateFile, pkg gosrc.Package) error {
		var current liveTemplate
		var loops []*parser.ForExpression
		v := visitor.New()
		walkTemplate := v.HTMLTemplate
		v.HTMLTemplate = func(n *parser.HTMLTemplate) error {
			current = walkedTemplate(n)
			return walkTemplate(n)
		}
		walkFor := v.ForExpression
		v.ForExpression = func(n *parser.ForExpression) error {
			loops = append(loops, n)
			defer func() { loops = loops[:len(loops)-1] }()
			return walkFor(n)
		}
		walkElement := v.Element
		v.Element = func(n *parser.Element) error {
			if current.lv != "" {
				if err := desugarHandlers(n, current, pkg); err != nil {
					return err
				}
			}
			return walkElement(n)
		}
		walkCall := v.TemplElementExpression
		v.TemplElementExpression = func(n *parser.TemplElementExpression) error {
			switch {
			case current.lv == "":
			case len(loops) > 0:
				n.Expression.Value = desugarRowID(n.Expression.Value, current, loops)
			default:
				n.Expression.Value = desugarWithID(n.Expression.Value, current)
			}
			return walkCall(n)
		}
		return tf.Visit(v)
	})
}

// liveTemplate holds the walked template's lv name, parameters and given ids.
type liveTemplate struct {
	lv     string
	params []gosrc.Param
	ids    map[string]int // each derived id so far, with its count
}

func newLiveTemplate(lv string, params []gosrc.Param) liveTemplate {
	return liveTemplate{lv: lv, params: params, ids: map[string]int{}}
}

// generateUniqueID returns a call's derived id, counting the template's repeats.
func (t liveTemplate) generateUniqueID(callee, arg string) string {
	id := "@" + callee
	if len(t.params) > 1 {
		p, err := gosrc.ParsePrimary(arg)
		if err == nil && p.Name == t.params[1].Name && strings.HasPrefix(p.Rest, ".") && !strings.ContainsAny(p.Rest, "/:\n") {
			id = p.Rest[1:]
		}
	}
	return t.unique(id)
}

// unique counts an id's uses in the template, marking a repeat with its count.
func (t liveTemplate) unique(id string) string {
	t.ids[id]++
	if n := t.ids[id]; n > 1 {
		return id + "~" + strconv.Itoa(n)
	}
	return id
}

// rowName returns the row id's name, the loop's collection, counted like an id.
func (t liveTemplate) rowName(f *parser.ForExpression) string {
	name := f.Expression.Value
	if loop, err := gosrc.ParseFor(f.Expression.Value); err == nil {
		name = loop.Range
		if p, err := gosrc.ParsePrimary(loop.Range); err == nil && len(t.params) > 1 && p.Name == t.params[1].Name && strings.HasPrefix(p.Rest, ".") {
			name = p.Rest[1:]
		}
	}
	return t.unique(name)
}

// usesTemplateParam reports whether a selector without & starts at a template parameter.
func (t liveTemplate) usesTemplateParam(selector string) bool {
	sel, err := gosrc.ParseSelector(selector)
	if err != nil || sel.Ptr {
		return false
	}
	for _, p := range t.params {
		if p.Name == sel.Path[0] {
			return true
		}
	}
	return false
}

// walkedTemplate reads the walked template's lv and parameters, or plain for a malformed signature.
func walkedTemplate(n *parser.HTMLTemplate) liveTemplate {
	t, err := templsrc.ParseTemplate(n)
	if err != nil {
		return newLiveTemplate("", nil)
	}
	lv, _ := t.Lv()
	return newLiveTemplate(lv, t.Params)
}

// desugarHandlers rewrites the element's handler attributes to live.On calls.
func desugarHandlers(e *parser.Element, t liveTemplate, pkg gosrc.Package) error {
	attrs, err := desugarAttrs(e.Attributes, t, pkg)
	if err != nil {
		return err
	}
	e.Attributes = attrs
	return nil
}

// desugarAttrs rewrites the handler attributes of a list and of its conditional attributes.
func desugarAttrs(list []parser.Attribute, t liveTemplate, pkg gosrc.Package) ([]parser.Attribute, error) {
	var attrs []parser.Attribute
	for _, a := range list {
		attrs = append(attrs, a)
		if c, ok := a.(*parser.ConditionalAttribute); ok {
			then, err := desugarAttrs(c.Then, t, pkg)
			if err != nil {
				return nil, err
			}
			orElse, err := desugarAttrs(c.Else, t, pkg)
			if err != nil {
				return nil, err
			}
			c.Then, c.Else = then, orElse
			continue
		}
		x, ok := a.(*parser.ExpressionAttribute)
		if !ok || !isHandlerKey(x.Key.String()) || isOnCall(x.Expression.Value) {
			continue
		}
		call, err := gosrc.ParseCall(x.Expression.Value)
		if err != nil || !t.usesTemplateParam(call.Fun) {
			x.Expression.Value = desugarOnCall(t.lv, x.Expression.Value)
			continue
		}
		args := call.Args
		if len(args) > 0 && args[0] == t.lv {
			args = args[1:]
		}
		values, err := desugarValueAttributes(x, call.Fun, args, t, pkg)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", x.Expression.Value, err)
		}
		for _, v := range values {
			if hasAttribute(list, v.Key.String()) {
				return nil, fmt.Errorf("%s: the element and the call both give %s", x.Expression.Value, v.Key.String())
			}
		}
		x.Expression.Value = desugarOnCall(t.lv, call.Fun)
		for _, v := range values {
			attrs = append(attrs, v)
		}
	}
	return attrs, nil
}

// desugarValueAttributes returns a phx-value attribute for each argument of a handler call.
func desugarValueAttributes(x *parser.ExpressionAttribute, method string, args []string, t liveTemplate, pkg gosrc.Package) ([]*parser.ExpressionAttribute, error) {
	if len(args) == 0 {
		return nil, nil
	}
	params, ok := methodValueParams(method, t.params, pkg)
	if !ok {
		return nil, fmt.Errorf("cannot find the parameters of %s in the package", method)
	}
	if len(args) > len(params) {
		return nil, fmt.Errorf("%s takes %d values, not %d", method, len(params), len(args))
	}
	var attrs []*parser.ExpressionAttribute
	text, from := x.Expression.Value, len(method)
	for i, arg := range args {
		offset := from + strings.Index(text[from:], arg)
		from = offset + len(arg)
		attrs = append(attrs, &parser.ExpressionAttribute{
			Key:        parser.ConstantAttributeKey{Name: "phx-value-" + params[i].Name},
			Expression: parser.Expression{Value: arg, Range: rangeIn(x.Expression, offset, len(arg))},
		})
	}
	return attrs, nil
}

// rangeIn returns the range of a slice of the expression's text.
func rangeIn(x parser.Expression, offset, length int) parser.Range {
	from := advance(x.Range.From, x.Value[:offset])
	return parser.Range{From: from, To: advance(from, x.Value[offset:offset+length])}
}

// advance moves a position past the text.
func advance(p parser.Position, text string) parser.Position {
	p.Index += int64(len(text))
	lines := strings.Count(text, "\n")
	if lines == 0 {
		p.Col += uint32(len(text))
		return p
	}
	p.Line += uint32(lines)
	p.Col = uint32(len(text) - strings.LastIndexByte(text, '\n') - 1)
	return p
}

// hasAttribute reports whether a list of attributes holds one with the key.
func hasAttribute(attrs []parser.Attribute, key string) bool {
	for _, a := range attrs {
		switch a := a.(type) {
		case *parser.ConstantAttribute:
			if a.Key.String() == key {
				return true
			}
		case *parser.ExpressionAttribute:
			if a.Key.String() == key {
				return true
			}
		}
	}
	return false
}

// methodValueParams returns the value parameters of the method named by a selector.
func methodValueParams(method string, params []gosrc.Param, pkg gosrc.Package) ([]gosrc.Param, bool) {
	sel, err := gosrc.ParseSelector(method)
	if err != nil || sel.Ptr {
		return nil, false
	}
	i := slices.IndexFunc(params, func(p gosrc.Param) bool { return p.Name == sel.Path[0] })
	if i < 0 {
		return nil, false
	}
	ref, ok := pkg.FieldType(params[i].Type, sel.Path[1:]...)
	if !ok {
		return nil, false
	}
	typ, found := pkg.Type(ref)
	if !found {
		return nil, false
	}
	sig, ok := typ.Method(sel.Sel)
	if !ok {
		return nil, false
	}
	if templsrc.LeadsWithCtx(sig.Params) {
		return sig.Params[1:], true
	}
	return sig.Params, true
}

// isHandlerKey reports whether an attribute with this key holds a handler.
func isHandlerKey(key string) bool {
	return strings.HasPrefix(key, "phx-") && !strings.HasPrefix(key, "phx-value-")
}

// isOnCall reports whether an expression is a live.On call.
func isOnCall(expr string) bool {
	call, err := gosrc.ParseCall(expr)
	return err == nil && strings.HasSuffix(call.Fun, ".On")
}
