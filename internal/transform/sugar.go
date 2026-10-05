// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/a-h/templ/parser/v2/visitor"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

// Sugar returns the transform that writes lv into handlers and ids into live calls.
func Sugar() Transform {
	return newTransform("sugar", func(tf *parser.TemplateFile, pkg gosrc.Package) error {
		var current liveTemplate
		var loops []*parser.ForExpression
		var recv *receivers
		v := visitor.New()
		walkTemplate := v.HTMLTemplate
		v.HTMLTemplate = func(n *parser.HTMLTemplate) error {
			current = walkedTemplate(n)
			recv = newReceivers(current.lv)
			if err := walkTemplate(n); err != nil {
				return err
			}
			n.Children = slices.Insert(n.Children, 0, recv.declarations(current, nil, nil, n.Expression.Range)...)
			return nil
		}
		v.IfExpression = func(n *parser.IfExpression) error {
			for _, nodes := range branchesOf(n) {
				if err := inScope(recv, *nodes, v); err != nil {
					return err
				}
			}
			return nil
		}
		v.SwitchExpression = func(n *parser.SwitchExpression) error {
			for _, c := range n.Cases {
				if err := inScope(recv, c.Children, v); err != nil {
					return err
				}
			}
			return nil
		}
		walkFor := v.ForExpression
		v.ForExpression = func(n *parser.ForExpression) error {
			loops = append(loops, n)
			defer func() { loops = loops[:len(loops)-1] }()
			recv.push()
			err := walkFor(n)
			recv.pop()
			if err != nil {
				return err
			}
			return declareRowLvs(n, current, recv, loops)
		}
		walkElement := v.Element
		v.Element = func(n *parser.Element) error {
			if current.lv != "" {
				if err := desugarHandlers(n, current, pkg, recv, loops); err != nil {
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
	lv       string
	params   []gosrc.Param
	ids      map[string]int                   // each derived id so far, with its count
	rowNames map[*parser.ForExpression]string // each loop's row name, once given
}

func newLiveTemplate(lv string, params []gosrc.Param) liveTemplate {
	return liveTemplate{lv: lv, params: params, ids: map[string]int{}, rowNames: map[*parser.ForExpression]string{}}
}

// declareRowLvs inserts row context declarations before the keyed element.
func declareRowLvs(f *parser.ForExpression, t liveTemplate, recv *receivers, loops []*parser.ForExpression) error {
	decls := recv.declarations(t, f, loops, f.Expression.Range)
	if len(decls) == 0 {
		return nil
	}
	at := 0
	if keyed := keyedElement(f); keyed != nil {
		at = slices.Index(f.Children, parser.Node(keyed))
	}
	f.Children = slices.Insert(f.Children, at, decls...)
	return nil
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

// rowName assigns each loop a collection-based name, counting repeats across loops.
func (t liveTemplate) rowName(f *parser.ForExpression) string {
	if name, ok := t.rowNames[f]; ok {
		return name
	}
	name := f.Expression.Value
	if loop, err := gosrc.ParseFor(f.Expression.Value); err == nil {
		name = loop.Range
		if p, err := gosrc.ParsePrimary(loop.Range); err == nil && len(t.params) > 1 && p.Name == t.params[1].Name && strings.HasPrefix(p.Rest, ".") {
			name = p.Rest[1:]
		}
	}
	t.rowNames[f] = t.unique(name)
	return t.rowNames[f]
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

// desugarHandlers rewrites the element's handler attributes to bennu.On calls.
func desugarHandlers(e *parser.Element, t liveTemplate, pkg gosrc.Package, recv *receivers, loops []*parser.ForExpression) error {
	attrs, err := desugarAttrs(e.Attributes, t, pkg, recv, loops)
	if err != nil {
		return err
	}
	e.Attributes = attrs
	return nil
}

// inScope visits branch nodes in a separate receiver-recording scope.
func inScope(recv *receivers, nodes []parser.Node, v *visitor.Visitor) error {
	recv.push()
	defer recv.pop()
	for _, n := range nodes {
		if err := n.Visit(v); err != nil {
			return err
		}
	}
	return nil
}

// desugarAttrs rewrites the handler attributes of a list and of its conditional attributes.
func desugarAttrs(list []parser.Attribute, t liveTemplate, pkg gosrc.Package, recv *receivers, loops []*parser.ForExpression) ([]parser.Attribute, error) {
	var attrs []parser.Attribute
	for _, a := range list {
		attrs = append(attrs, a)
		if c, ok := a.(*parser.ConditionalAttribute); ok {
			then, err := desugarAttrsInScope(c.Then, t, pkg, recv, loops)
			if err != nil {
				return nil, err
			}
			orElse, err := desugarAttrsInScope(c.Else, t, pkg, recv, loops)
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
		if err != nil || !t.usesTemplateParam(call.Fun) && !t.usesLoopVar(call.Fun, loops) {
			lv, err := t.handlerLv(x.Expression.Value, pkg, recv, loops)
			if err != nil {
				return nil, err
			}
			x.Expression.Value = desugarOnCall(lv, x.Expression.Value)
			continue
		}
		args := call.Args
		if len(args) > 0 && args[0] == t.lv {
			args = args[1:]
		}
		values, err := desugarValueAttributes(x, call.Fun, args, t, pkg, loops)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", x.Expression.Value, err)
		}
		for _, v := range values {
			if hasAttribute(list, v.Key.String()) {
				return nil, fmt.Errorf("%s: the element and the call both give %s", x.Expression.Value, v.Key.String())
			}
		}
		lv, err := t.handlerLv(call.Fun, pkg, recv, loops)
		if err != nil {
			return nil, err
		}
		x.Expression.Value = desugarOnCall(lv, call.Fun)
		for _, v := range values {
			attrs = append(attrs, v)
		}
	}
	return attrs, nil
}

// desugarAttrsInScope rewrites an attribute branch in a separate receiver-recording scope.
func desugarAttrsInScope(list []parser.Attribute, t liveTemplate, pkg gosrc.Package, recv *receivers, loops []*parser.ForExpression) ([]parser.Attribute, error) {
	recv.push()
	defer recv.pop()
	return desugarAttrs(list, t, pkg, recv, loops)
}

// handlerLv selects the template or recorded receiver context for a handler's bennu.On call.
func (t liveTemplate) handlerLv(method string, pkg gosrc.Package, recv *receivers, loops []*parser.ForExpression) (string, error) {
	rec, ok, err := t.recordedReceiver(method, pkg, loops)
	if err != nil {
		return "", err
	}
	if ok {
		return recv.site(rec), nil
	}
	return t.lv, nil
}

// usesLoopVar reports whether a selector starts at an enclosing loop's element variable.
func (t liveTemplate) usesLoopVar(selector string, loops []*parser.ForExpression) bool {
	sel, err := gosrc.ParseSelector(selector)
	if err != nil || sel.Ptr {
		return false
	}
	for _, f := range loops {
		if loop, err := gosrc.ParseFor(f.Expression.Value); err == nil && loop.Value == sel.Path[0] {
			return true
		}
	}
	return false
}

// desugarValueAttributes returns a phx-value attribute for each argument of a handler call.
func desugarValueAttributes(x *parser.ExpressionAttribute, method string, args []string, t liveTemplate, pkg gosrc.Package, loops []*parser.ForExpression) ([]*parser.ExpressionAttribute, error) {
	if len(args) == 0 {
		return nil, nil
	}
	params, ok := t.methodValueParams(method, pkg, loops)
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

// methodValueParams resolves a method's parameters, excluding an initial live context.
func (t liveTemplate) methodValueParams(method string, pkg gosrc.Package, loops []*parser.ForExpression) ([]gosrc.Param, bool) {
	sel, err := gosrc.ParseSelector(method)
	if err != nil || sel.Ptr {
		return nil, false
	}
	var root gosrc.TypeRef
	if i := slices.IndexFunc(t.params, func(p gosrc.Param) bool { return p.Name == sel.Path[0] }); i >= 0 {
		root = t.params[i].Type
	} else {
		k := slices.IndexFunc(loops, func(f *parser.ForExpression) bool {
			loop, err := gosrc.ParseFor(f.Expression.Value)
			return err == nil && loop.Value == sel.Path[0]
		})
		if k < 0 {
			return nil, false
		}
		elem, err := t.elementType(k, loops, pkg)
		if err != nil {
			return nil, false
		}
		root = elem
	}
	ref, ok := pkg.FieldType(root, sel.Path[1:]...)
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

// isOnCall reports whether an expression is a bennu.On call.
func isOnCall(expr string) bool {
	call, err := gosrc.ParseCall(expr)
	return err == nil && strings.HasSuffix(call.Fun, ".On")
}
