// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/a-h/templ/parser/v2/visitor"
	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

// sugar returns the transform that writes lv into handlers and ids into live calls.
func sugar(structs formstruct.Structs) Transform {
	return newTransform("sugar", func(tf *parser.TemplateFile, pkg gosrc.Package) error {
		imports, err := templsrc.Imports(tf)
		if err != nil {
			return err
		}
		var current liveTemplate
		var loops []*parser.ForExpression
		var recv *receivers
		v := visitor.New()
		walkTemplate := v.HTMLTemplate
		v.HTMLTemplate = func(n *parser.HTMLTemplate) error {
			current = walkedTemplate(n, imports)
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
		var forms []formScope // the enclosing forms, innermost last
		walkElement := v.Element
		v.Element = func(n *parser.Element) error {
			if current.lv == "" {
				return walkElement(n)
			}
			lv := current.lv
			form, isForm, err := desugarForm(n, current, pkg, structs, loops)
			if err != nil {
				return err
			}
			if isForm {
				lv = form.lv
			}
			if err := desugarHandlers(n, lv, current, pkg, recv, loops); err != nil {
				return err
			}
			if len(forms) > 0 {
				if err := desugarValue(n, forms[len(forms)-1]); err != nil {
					return err
				}
			}
			if isForm {
				forms = append(forms, form)
				defer func() { forms = forms[:len(forms)-1] }()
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
	bennu    string // the file's name for the bennu package
	params   []gosrc.Param
	ids      map[string]int                   // each derived id so far, with its count
	rowNames map[*parser.ForExpression]string // each loop's row name, once given
}

func newLiveTemplate(lv, bennu string, params []gosrc.Param) liveTemplate {
	return liveTemplate{lv: lv, bennu: bennu, params: params, ids: map[string]int{}, rowNames: map[*parser.ForExpression]string{}}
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
func walkedTemplate(n *parser.HTMLTemplate, imports []gosrc.Import) liveTemplate {
	t, err := templsrc.ParseTemplate(n, imports)
	if err != nil {
		return newLiveTemplate("", "", nil)
	}
	lv, _ := t.Lv()
	return newLiveTemplate(lv, t.BennuName(), t.Params)
}

// desugarHandlers rewrites the element's handler attributes to livegen.On calls with lv,
// or with a recorded receiver's lv.
func desugarHandlers(e *parser.Element, lv string, t liveTemplate, pkg gosrc.Package, recv *receivers, loops []*parser.ForExpression) error {
	attrs, err := desugarAttrs(e.Attributes, lv, t, pkg, recv, loops)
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
func desugarAttrs(list []parser.Attribute, lv string, t liveTemplate, pkg gosrc.Package, recv *receivers, loops []*parser.ForExpression) ([]parser.Attribute, error) {
	var attrs []parser.Attribute
	for _, a := range list {
		attrs = append(attrs, a)
		if c, ok := a.(*parser.ConditionalAttribute); ok {
			then, err := desugarAttrsInScope(c.Then, lv, t, pkg, recv, loops)
			if err != nil {
				return nil, err
			}
			orElse, err := desugarAttrsInScope(c.Else, lv, t, pkg, recv, loops)
			if err != nil {
				return nil, err
			}
			c.Then, c.Else = then, orElse
			continue
		}
		x, ok := a.(*parser.ExpressionAttribute)
		if !ok || !isHandlerKey(x.Key.String()) {
			continue
		}
		if isOnCall(x.Expression.Value, t.bennu) {
			return nil, onCallError(x.Key.String(), x.Expression.Value)
		}
		call, err := gosrc.ParseCall(x.Expression.Value)
		if err != nil || !t.usesTemplateParam(call.Fun) && !t.usesLoopVar(call.Fun, loops) {
			on, err := t.handlerLv(x.Expression.Value, lv, pkg, recv, loops)
			if err != nil {
				return nil, err
			}
			x.Expression.Value = desugarOnCall(on, x.Expression.Value)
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
		on, err := t.handlerLv(call.Fun, lv, pkg, recv, loops)
		if err != nil {
			return nil, err
		}
		x.Expression.Value = desugarOnCall(on, call.Fun)
		for _, v := range values {
			attrs = append(attrs, v)
		}
	}
	return attrs, nil
}

// desugarAttrsInScope rewrites an attribute branch in a separate receiver-recording scope.
func desugarAttrsInScope(list []parser.Attribute, lv string, t liveTemplate, pkg gosrc.Package, recv *receivers, loops []*parser.ForExpression) ([]parser.Attribute, error) {
	recv.push()
	defer recv.pop()
	return desugarAttrs(list, lv, t, pkg, recv, loops)
}

// handlerLv selects a recorded receiver's context for a handler's livegen.On call, or lv.
func (t liveTemplate) handlerLv(method, lv string, pkg gosrc.Package, recv *receivers, loops []*parser.ForExpression) (string, error) {
	rec, ok, err := t.recordedReceiver(method, pkg, loops)
	if err != nil {
		return "", err
	}
	if ok {
		return recv.site(rec), nil
	}
	return lv, nil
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
	root, ok := t.rootType(sel.Path[0], pkg, loops)
	if !ok {
		return nil, false
	}
	ref, ok := pkg.TypeAt(root, sel.Path[1:]...)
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

// rootType resolves a selector's first name: a template parameter, or a loop's element.
func (t liveTemplate) rootType(name string, pkg gosrc.Package, loops []*parser.ForExpression) (gosrc.TypeRef, bool) {
	if i := slices.IndexFunc(t.params, func(p gosrc.Param) bool { return p.Name == name }); i >= 0 {
		return t.params[i].Type, true
	}
	k := slices.IndexFunc(loops, func(f *parser.ForExpression) bool {
		loop, err := gosrc.ParseFor(f.Expression.Value)
		return err == nil && loop.Value == name
	})
	if k < 0 {
		return gosrc.TypeRef{}, false
	}
	elem, err := t.elementType(k, loops, pkg)
	if err != nil {
		return gosrc.TypeRef{}, false
	}
	return elem, true
}

// isHandlerKey reports whether an attribute with this key holds a handler.
func isHandlerKey(key string) bool {
	return strings.HasPrefix(key, "phx-") && !strings.HasPrefix(key, "phx-value-")
}

// isOnCall reports whether an expression calls On of bennu or of livegen.
func isOnCall(expr, bennu string) bool {
	call, err := gosrc.ParseCall(expr)
	return err == nil && (call.Fun == bennu+".On" || call.Fun == templsrc.LivegenPkgName+".On")
}

// onCallError rejects a hand-written On call and names the attribute to write.
func onCallError(key, expr string) error {
	call, err := gosrc.ParseCall(expr)
	if err != nil || len(call.Args) == 0 {
		return fmt.Errorf("%s={ %s }: On belongs to generated code, so name the handler's method alone", key, expr)
	}
	return fmt.Errorf("%s={ %s }: On belongs to generated code, so write %s={ %s }", key, expr, key, call.Args[len(call.Args)-1])
}

// formScope is a form element's field, its form struct and its handlers' lv.
type formScope struct {
	field string            // the form's field, as a selector: s.Profile
	form  formstruct.Struct // the field's type, a form struct
	lv    string            // lv of the form's own handlers
}

func newFormScope(field string, form formstruct.Struct, lv string) formScope {
	return formScope{field: field, form: form, lv: lv}
}

// desugarForm writes a form's livegen.For call with its sync, and returns its scope.
//
//	<form for={ s.Profile }>   livegen.For(lv.WithID("Profile"), &s.Profile, _form.Sync): a field of the state
//	<form for={ t.Edit }>      livegen.For(lv, &t.Edit, _form.Sync): a field of a loop's element
func desugarForm(e *parser.Element, t liveTemplate, pkg gosrc.Package, structs formstruct.Structs, loops []*parser.ForExpression) (formScope, bool, error) {
	x := forAttribute(e)
	if x == nil {
		return formScope{}, false, nil
	}
	if call, err := gosrc.ParseCall(x.Expression.Value); err == nil && strings.HasSuffix(call.Fun, ".For") {
		if field := forField(call); field != "" {
			return formScope{}, false, fmt.Errorf("for={ %s }: reference an object with embedded form.Form, for={ %s }", x.Expression.Value, field)
		}
		return formScope{}, false, fmt.Errorf("for={ %s }: reference an object with embedded form.Form", x.Expression.Value)
	}
	field, form, ok, err := t.formField(x.Expression.Value, pkg, structs, loops)
	if err != nil {
		return formScope{}, false, fmt.Errorf("for={ %s }: %w", x.Expression.Value, err)
	}
	if !ok {
		return formScope{}, false, nil
	}
	lv := t.lv
	if id, ok := t.stateFieldID(field); ok {
		lv = formWithID(t.lv, id)
	}
	x.Expression.Value = desugarForCall(lv, field)
	return newFormScope(field, form, lv), true, nil
}

// forField returns the field a hand-written For call names: its pointer argument, else its last, or empty.
func forField(call gosrc.Call) string {
	for _, arg := range call.Args {
		if field, ok := strings.CutPrefix(arg, "&"); ok {
			return field
		}
	}
	if len(call.Args) == 0 {
		return ""
	}
	return call.Args[len(call.Args)-1]
}

// forAttribute returns a form element's for={ ... } attribute, or nil for another element.
func forAttribute(e *parser.Element) *parser.ExpressionAttribute {
	if e.Name != "form" {
		return nil
	}
	for _, a := range e.Attributes {
		if x, ok := a.(*parser.ExpressionAttribute); ok && x.Key.String() == "for" {
			return x
		}
	}
	return nil
}

// formField finds a selector's form struct, and returns the selector as Go prints it.
func (t liveTemplate) formField(expr string, pkg gosrc.Package, structs formstruct.Structs, loops []*parser.ForExpression) (string, formstruct.Struct, bool, error) {
	sel, err := gosrc.ParseSelector(expr)
	if err != nil || sel.Ptr || len(sel.Path) == 0 {
		return "", formstruct.Struct{}, false, nil
	}
	root, ok := t.rootType(sel.Path[0], pkg, loops)
	if !ok {
		return "", formstruct.Struct{}, false, nil
	}
	ref, ok := pkg.TypeAt(root, append(slices.Clone(sel.Path[1:]), sel.Sel)...)
	if !ok {
		return "", formstruct.Struct{}, false, nil
	}
	form, found := structs.Lookup(ref)
	if !found {
		return "", formstruct.Struct{}, false, nil
	}
	if ref.Pointer {
		return "", formstruct.Struct{}, false, fmt.Errorf("%s holds a pointer to a form, so declare it as a value", sel.Sel)
	}
	return strings.Join(append(slices.Clone(sel.Path), sel.Sel), "."), form, true, nil
}

// stateFieldID returns the id of a field of the state: its path after the state parameter.
func (t liveTemplate) stateFieldID(field string) (string, bool) {
	root, path, ok := strings.Cut(field, ".")
	if !ok || len(t.params) < 2 || root != t.params[1].Name {
		return "", false
	}
	return path, true
}

// desugarValue rewrites the value attributes of a text input in a form to the form's texts.
//
//	<input name="age" value={ s.Profile.Age }/>      value={ s.Profile.Text("age") }, from form:"age"
//	<input type="radio" value={ s.Profile.Size }/>   as written: a radio's value is its option
func desugarValue(e *parser.Element, form formScope) error {
	if e.Name != "input" || !textInput(e) {
		return nil
	}
	return form.desugarValues(e.Attributes)
}

// textInput reports whether an input's value is its text: a type written as text, other than checkbox or radio.
func textInput(e *parser.Element) bool {
	for _, a := range e.Attributes {
		if x, ok := a.(*parser.ExpressionAttribute); ok && x.Key.String() == "type" {
			return false
		}
	}
	typ := templsrc.ConstantAttribute(e, "type")
	return typ != "checkbox" && typ != "radio"
}

// desugarValues rewrites the value attributes of a list and of its conditional attributes.
func (f formScope) desugarValues(list []parser.Attribute) error {
	for _, a := range list {
		switch a := a.(type) {
		case *parser.ConditionalAttribute:
			if err := f.desugarValues(a.Then); err != nil {
				return err
			}
			if err := f.desugarValues(a.Else); err != nil {
				return err
			}
		case *parser.ExpressionAttribute:
			if a.Key.String() != "value" {
				continue
			}
			text, ok, err := f.text(a.Expression.Value)
			if err != nil {
				return err
			}
			if ok {
				a.Expression.Value = text
			}
		}
	}
	return nil
}

// text returns the form's Text call for a selector of one of its tagged fields.
func (f formScope) text(expr string) (string, bool, error) {
	sel, err := gosrc.ParseSelector(expr)
	if err != nil || sel.Ptr || strings.Join(sel.Path, ".") != f.field {
		return "", false, nil
	}
	fd, tagged := f.form.Fields().ByName(sel.Sel)
	switch {
	case tagged && fd.IsList():
		return "", false, nil // a list's boxes read the field
	case tagged:
		return desugarTextCall(f.field, fd.InputName), true, nil
	case slices.ContainsFunc(f.form.Type().Fields(), func(g gosrc.Field) bool { return g.Name == sel.Sel }):
		return "", false, fmt.Errorf("value={ %s }: %s has no form tag, so the form reads no input into it", expr, sel.Sel)
	}
	return "", false, nil
}
