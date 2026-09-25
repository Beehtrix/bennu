// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform

import (
	"fmt"
	"path"
	"reflect"
	"strconv"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/a-h/templ/parser/v2/visitor"
	"github.com/bilus/live-templ/gosrc"
	"github.com/bilus/live-templ/live"
)

// Sugar returns the transform that writes lv into handlers and component calls.
func Sugar() Transform {
	return newTransform("sugar", func(tf *parser.TemplateFile, pkg gosrc.Package) error {
		lvs := lvNames(tf)
		var current liveTemplate
		v := visitor.New()
		walkTemplate := v.HTMLTemplate
		v.HTMLTemplate = func(n *parser.HTMLTemplate) error {
			name, params := signature(n.Expression.Value)
			current = newLiveTemplate(lvs[name], params)
			return walkTemplate(n)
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
			if current.lv != "" {
				n.Expression.Value = withLv(n.Expression.Value, current, lvs)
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

// segment returns a call's derived id, counting the template's repeats.
func (t liveTemplate) segment(callee, arg string) string {
	id := "@" + callee
	if len(t.params) > 1 {
		p, err := gosrc.ParsePrimary(arg)
		if err == nil && p.Name == t.params[1].Name && strings.HasPrefix(p.Rest, ".") && !strings.ContainsAny(p.Rest, "/:\n") {
			id = p.Rest[1:]
		}
	}
	t.ids[id]++
	if n := t.ids[id]; n > 1 {
		return id + "~" + strconv.Itoa(n)
	}
	return id
}

// hasParam reports whether a selector without & starts at a template parameter.
func (t liveTemplate) hasParam(selector string) bool {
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

var (
	livePkgName = path.Base(reflect.TypeOf(live.App{}).PkgPath())
	ctxTypeName = reflect.TypeOf(live.Ctx{}).Name()
)

// isCtx reports whether a parameter has type live.Ctx.
func isCtx(p gosrc.Param) bool {
	return p.Type.Pkg == livePkgName && p.Type.Name == ctxTypeName && !p.Type.Pointer
}

// lvNames returns the lv parameter's name of each live template in the file.
func lvNames(tf *parser.TemplateFile) map[string]string {
	lvs := map[string]string{}
	for _, n := range tf.Nodes {
		t, ok := n.(*parser.HTMLTemplate)
		if !ok {
			continue
		}
		name, params := signature(t.Expression.Value)
		if len(params) > 0 && isCtx(params[0]) {
			lvs[name] = params[0].Name
		}
	}
	return lvs
}

// signature splits a template's signature into its name and its parameters.
func signature(text string) (string, []gosrc.Param) {
	name, rest, ok := strings.Cut(text, "(")
	if !ok {
		return strings.TrimSpace(text), nil
	}
	params, err := gosrc.ParseParams(strings.TrimSuffix(strings.TrimSpace(rest), ")"))
	if err != nil {
		return strings.TrimSpace(name), nil
	}
	return strings.TrimSpace(name), params
}

// desugarHandlers rewrites the element's handler attributes to live.On calls.
func desugarHandlers(e *parser.Element, t liveTemplate, pkg gosrc.Package) error {
	var attrs []parser.Attribute
	for _, a := range e.Attributes {
		attrs = append(attrs, a)
		x, ok := a.(*parser.ExpressionAttribute)
		if !ok || !isHandlerKey(x.Key.String()) || isOnCall(x.Expression.Value) {
			continue
		}
		call, err := gosrc.ParseCall(x.Expression.Value)
		if err != nil || !t.hasParam(call.Fun) {
			x.Expression.Value = onCall(t.lv, x.Expression.Value)
			continue
		}
		args := call.Args
		if len(args) > 0 && strings.TrimSpace(args[0]) == t.lv {
			args = args[1:]
		}
		values, err := valueAttributes(x, call.Fun, args, t, pkg)
		if err != nil {
			return fmt.Errorf("%s: %w", x.Expression.Value, err)
		}
		for _, v := range values {
			if hasAttribute(e, v.Key.String()) {
				return fmt.Errorf("%s: the element and the call both give %s", x.Expression.Value, v.Key.String())
			}
		}
		x.Expression.Value = onCall(t.lv, call.Fun)
		for _, v := range values {
			attrs = append(attrs, v)
		}
	}
	e.Attributes = attrs
	return nil
}

// onCall returns the live.On call for a method value.
func onCall(lv, method string) string {
	return fmt.Sprintf("%s.On(%s, %s)", livePkgName, lv, method)
}

// valueAttributes returns a phx-value attribute for each argument of a handler call.
func valueAttributes(x *parser.ExpressionAttribute, method string, args []string, t liveTemplate, pkg gosrc.Package) ([]*parser.ExpressionAttribute, error) {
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

// hasAttribute reports whether the element has an attribute with the key.
func hasAttribute(e *parser.Element, key string) bool {
	for _, a := range e.Attributes {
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
	var typ gosrc.Type
	found := false
	for _, p := range params {
		if p.Name == sel.Path[0] {
			typ, found = pkg.Type(p.Type)
		}
	}
	for _, name := range sel.Path[1:] {
		if !found {
			break
		}
		field, ok := typ.Field(name)
		if !ok {
			return nil, false
		}
		typ, found = pkg.Type(field.Type)
	}
	if !found {
		return nil, false
	}
	sig, ok := typ.Method(sel.Sel)
	if !ok {
		return nil, false
	}
	if len(sig.Params) > 0 && isCtx(sig.Params[0]) {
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

// withLv writes lv first, with a derived id or a marked written id.
func withLv(expr string, t liveTemplate, lvs map[string]string) string {
	call, err := gosrc.ParseCall(expr)
	if err != nil {
		return expr
	}
	lv := t.lv
	args := call.Args
	open := strings.IndexByte(expr, '(')
	if lvs[call.Fun] != "" && !leadsWithLv(args, lv) {
		if len(args) == 0 {
			return expr[:open+1] + lv + expr[open+1:]
		}
		expr = expr[:open+1] + lv + ", " + expr[open+1:]
		args = append([]string{lv}, args...)
	}
	if len(args) == 0 {
		return expr
	}
	rest := expr[open+1:]
	at := open + 1 + len(rest) - len(strings.TrimLeft(rest, " \t\n"))
	if strings.TrimSpace(args[0]) != lv {
		return markExplicitID(expr, at, args[0], lv)
	}
	if len(args) < 2 {
		return expr
	}
	id := t.segment(call.Fun, args[1])
	return expr[:at] + lv + ".WithID(" + strconv.Quote(id) + ")" + expr[at+len(lv):]
}

// markExplicitID puts # in front of the id in lv.WithID, literal or not.
func markExplicitID(expr string, at int, first, lv string) string {
	call, err := gosrc.ParseCall(first)
	if err != nil || call.Fun != lv+".WithID" || len(call.Args) != 1 {
		return expr
	}
	arg := strings.TrimSpace(call.Args[0])
	offset := at + strings.Index(expr[at:], arg)
	id, err := strconv.Unquote(arg)
	switch {
	case err != nil:
		return expr[:offset] + `"#" + ` + arg + expr[offset+len(arg):]
	case id == "":
		return expr
	default:
		return expr[:offset] + strconv.Quote("#"+id) + expr[offset+len(arg):]
	}
}

// leadsWithLv reports whether the arguments start with lv, alone or with WithID.
func leadsWithLv(args []string, lv string) bool {
	if len(args) == 0 {
		return false
	}
	first := strings.TrimSpace(args[0])
	return first == lv || strings.HasPrefix(first, lv+".WithID(")
}
