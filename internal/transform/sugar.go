// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform

import (
	"errors"
	"fmt"
	"go/ast"
	goparser "go/parser"
	"go/token"
	"go/types"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/a-h/templ/parser/v2/visitor"
	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
	"github.com/bilus/bennu/livegen"
)

// sugar returns the transform that writes lv into handlers and ids into live calls.
func sugar(structs formstruct.Structs) Transform {
	return newTransform("sugar", func(tf *parser.TemplateFile, pkg gosrc.Package) error {
		imports, err := templsrc.Imports(tf)
		if err != nil {
			return err
		}
		for _, n := range tf.Nodes {
			if t, ok := n.(*parser.HTMLTemplate); ok {
				if err := desugarTemplate(t, imports, pkg, structs); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// templateWalk holds one template's state across the walk of its nodes.
type templateWalk struct {
	t       liveTemplate
	pkg     gosrc.Package
	structs formstruct.Structs
	recv    *receivers
	loops   []*parser.ForExpression // the enclosing loops, innermost last
	forms   []formScope             // the enclosing forms, innermost last
}

// desugarTemplate desugars one template's handlers, forms and live calls,
// then declares its receivers' lv first:
//
//	templ p(lv bennu.Ctx, s *S) { <b phx-click={ s.Stats.Hit }>x</b> }
//
// gains {{ _lv_1 := lv.WithField("Stats") }} before the <b>.
func desugarTemplate(n *parser.HTMLTemplate, imports []gosrc.Import, pkg gosrc.Package, structs formstruct.Structs) error {
	w := &templateWalk{t: walkedTemplate(n, imports), pkg: pkg, structs: structs, recv: newReceivers()}
	if err := n.Visit(w.visitor()); err != nil {
		return err
	}
	decls, err := w.recv.declarations(w.t, nil, nil, n.Expression.Range)
	if err != nil {
		return err
	}
	n.Children = slices.Insert(n.Children, 0, decls...)
	return nil
}

// visitor returns templ's walk with the template's overrides.
func (w *templateWalk) visitor() *visitor.Visitor {
	v := visitor.New()
	// Each branch records its receivers in a scope of its own:
	//
	//	if s.On {
	//		<b phx-click={ s.Stats.Hit }>x</b>   records &s.Stats
	//	}
	//	<i phx-click={ s.Stats.Hit }>y</i>      records &s.Stats again
	v.IfExpression = func(n *parser.IfExpression) error {
		for _, nodes := range branchesOf(n) {
			if err := inScope(w.recv, *nodes, v); err != nil {
				return err
			}
		}
		return nil
	}
	// Each case records its receivers in a scope of its own, like an if's branch:
	//
	//	switch s.Tab {
	//	case 1:
	//		<b phx-click={ s.Stats.Hit }>x</b>
	//	}
	v.SwitchExpression = func(n *parser.SwitchExpression) error {
		for _, c := range n.Cases {
			if err := inScope(w.recv, c.Children, v); err != nil {
				return err
			}
		}
		return nil
	}
	walkFor := v.ForExpression
	// A row, with its receivers' lv declared before the keyed element:
	//
	//	for _, it := range s.Items {
	//		<li key={ it.ID } phx-click={ it.Bump }>x</li>
	//	}
	//
	// gains, before the <li>:
	//
	//	{{ /* row lv */ _lv_1 := lv.WithField("Items").WithKey(_key3_5) }}
	v.ForExpression = func(n *parser.ForExpression) error {
		w.loops = append(w.loops, n)
		defer func() { w.loops = w.loops[:len(w.loops)-1] }()
		w.recv.push()
		err := walkFor(n)
		w.recv.pop()
		if err != nil {
			return err
		}
		return declareRowLvs(n, w.t, w.recv, w.loops)
	}
	walkElement := v.Element
	// An element's handlers, a form, and a text input in a form:
	//
	//	<b phx-click={ s.Inc }>x</b>                  phx-click={ livegen.On(lv, "Inc", s.Inc) }
	//	<form for={ s.Profile }>                      for={ livegen.For(lv, &s.Profile, _form.Sync) }
	//	<input name="age" value={ s.Profile.Age }/>   value={ s.Profile.Text("age") }
	v.Element = func(n *parser.Element) error {
		if w.t.lv == "" {
			return walkElement(n)
		}
		form, isForm, err := desugarForm(n, w.t, w.pkg, w.structs, w.loops)
		if err != nil {
			return err
		}
		if err := desugarHandlers(n, fieldPath(form.field), w.t.lv, w.t, w.pkg, w.recv, w.loops); err != nil {
			return err
		}
		if len(w.forms) > 0 {
			if err := desugarValue(n, w.forms[len(w.forms)-1]); err != nil {
				return err
			}
		}
		if isForm {
			w.forms = append(w.forms, form)
			defer func() { w.forms = w.forms[:len(w.forms)-1] }()
		}
		return walkElement(n)
	}
	walkCall := v.TemplElementExpression
	// A live call's lv, with its state's path, or with the row's path in a loop:
	//
	//	@cell(lv, &s.Left)       @cell(lv.WithField("Left"), &s.Left)
	//	@cell(lv, &it.Counter)   @cell(lv.WithField("Items").WithKey(_key3_5).WithField("Counter"), &it.Counter)
	v.TemplElementExpression = func(n *parser.TemplElementExpression) error {
		switch {
		case w.t.lv == "":
		case len(w.loops) > 0:
			value, err := desugarRowID(n.Expression.Value, w.t, w.loops)
			if err != nil {
				return err
			}
			n.Expression.Value = value
		default:
			value, err := desugarWithID(n.Expression.Value, w.t)
			if err != nil {
				return err
			}
			n.Expression.Value = value
		}
		return walkCall(n)
	}
	return v
}

// liveTemplate holds the walked template's lv name, parameters and given ids.
type liveTemplate struct {
	lv       string
	bennu    string // the file's name for the bennu package
	params   []gosrc.Param
	rowPaths map[*parser.ForExpression][]pathStep // each loop's row path, once given
	keys     map[string]*parser.ForExpression     // each collection's first keyed loop
}

func newLiveTemplate(lv, bennu string, params []gosrc.Param) liveTemplate {
	return liveTemplate{lv: lv, bennu: bennu, params: params, rowPaths: map[*parser.ForExpression][]pathStep{}, keys: map[string]*parser.ForExpression{}}
}

// declareRowLvs inserts row context declarations before the keyed element.
func declareRowLvs(f *parser.ForExpression, t liveTemplate, recv *receivers, loops []*parser.ForExpression) error {
	decls, err := recv.declarations(t, f, loops, f.Expression.Range)
	if err != nil || len(decls) == 0 {
		return err
	}
	at := 0
	if keyed := keyedElement(f); keyed != nil {
		at = slices.Index(f.Children, parser.Node(keyed))
	}
	f.Children = slices.Insert(f.Children, at, decls...)
	return nil
}

// rowPath returns the steps to loop k's element: its range's path, then its key.
func (t liveTemplate) rowPath(k int, loops []*parser.ForExpression) ([]pathStep, error) {
	if steps, ok := t.rowPaths[loops[k]]; ok {
		return steps, nil
	}
	header := loops[k].Expression.Value
	loop, err := gosrc.ParseFor(header)
	if err != nil {
		return nil, fmt.Errorf("for %s: not a range over a collection, so no id can name its rows", header)
	}
	steps, err := t.rangePath(loop.Range, k, loops)
	if errors.Is(err, errNoPath) {
		return nil, fmt.Errorf("for %s: %s is not a field path from %s or from an outer loop's element, so no id can name its rows", header, loop.Range, t.stateName())
	}
	if err != nil {
		return nil, err // an outer loop's rows have no path
	}
	if err := t.checkKey(loops[k], loop, staticText(steps)); err != nil {
		return nil, err
	}
	steps = append(steps, newPathStep('[', KeyVar(loops[k])))
	t.rowPaths[loops[k]] = steps
	return steps, nil
}

// checkKey keeps one key per collection, so a row's id names one element.
func (t liveTemplate) checkKey(f *parser.ForExpression, loop gosrc.For, collection string) error {
	key, norm, ok := loopKey(f, loop)
	if !ok {
		return nil // a row without a key attribute
	}
	if norm == indexKey && sliced(loop.Range) {
		return fmt.Errorf("for %s: the key %s counts positions in %s, not in its collection, so key the rows by the element", f.Expression.Value, key, loop.Range)
	}
	first, seen := t.keys[collection]
	if !seen {
		t.keys[collection] = f
		return nil
	}
	firstLoop, err := gosrc.ParseFor(first.Expression.Value)
	if err != nil {
		return err
	}
	if firstKey, firstNorm, _ := loopKey(first, firstLoop); firstNorm != norm {
		return fmt.Errorf("for %s: the key %s differs from %s, the key of an earlier loop over the same collection; every loop over one collection takes one key, so a row's id names one element", f.Expression.Value, key, firstKey)
	}
	return nil
}

// indexKey and elementKey stand for the loop's index and element in a key's normal form.
const (
	indexKey   = "_index"
	elementKey = "_element"
)

// loopKey returns the row's key, and its form with the loop's index and element renamed.
func loopKey(f *parser.ForExpression, loop gosrc.For) (key, norm string, ok bool) {
	el := keyedElement(f)
	if el == nil {
		return "", "", false
	}
	for _, a := range el.Attributes {
		x, isExpr := a.(*parser.ExpressionAttribute)
		if !isExpr || x.Key.String() != "key" {
			continue
		}
		key = strings.TrimSpace(x.Expression.Value)
		e, err := goparser.ParseExpr(key)
		if err != nil {
			return key, key, true
		}
		renameLoopVars(e, loop)
		return key, types.ExprString(e), true
	}
	return "", "", false
}

// renameLoopVars renames the loop's index and element in a key, outside selected names.
func renameLoopVars(e ast.Expr, loop gosrc.For) {
	ast.Inspect(e, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			renameLoopVars(sel.X, loop)
			return false // the selected name is no variable
		}
		if id, ok := n.(*ast.Ident); ok && id.Name != "_" {
			switch id.Name {
			case loop.Index:
				id.Name = indexKey
			case loop.Value:
				id.Name = elementKey
			}
		}
		return true
	})
}

// sliced reports whether a range is a slice expression, through parentheses, & and *.
func sliced(rangeOf string) bool {
	e, err := goparser.ParseExpr(rangeOf)
	for err == nil {
		switch x := e.(type) {
		case *ast.ParenExpr:
			e = x.X
		case *ast.StarExpr:
			e = x.X
		case *ast.UnaryExpr:
			e = x.X
		case *ast.SliceExpr:
			return true
		default:
			return false
		}
	}
	return false
}

// rangePath returns the steps to a range's collection.
func (t liveTemplate) rangePath(rangeOf string, k int, loops []*parser.ForExpression) ([]pathStep, error) {
	e, err := goparser.ParseExpr(rangeOf)
	if err != nil {
		return nil, errNoPath
	}
	return t.exprPath(e, k, loops)
}

// argPath returns a state argument's field steps, none for the state itself, false for no path.
func (t liveTemplate) argPath(arg string) ([]pathStep, bool) {
	e, err := goparser.ParseExpr(arg)
	if err != nil {
		return nil, false
	}
	steps, err := t.exprPath(e, 0, nil)
	if err != nil || slices.ContainsFunc(steps, func(s pathStep) bool { return s.mark == '(' }) {
		return nil, false // a method's result may be another object on each call
	}
	return steps, true
}

// stateName returns the name of the template's state parameter, for a message.
func (t liveTemplate) stateName() string {
	if len(t.params) < 2 {
		return "the template's state"
	}
	return t.params[1].Name
}

// errNoPath reports an expression without a path in the state.
var errNoPath = errors.New("no path in the state")

// exprPath reads an expression's steps through slices, parentheses, & and *.
func (t liveTemplate) exprPath(e ast.Expr, k int, loops []*parser.ForExpression) ([]pathStep, error) {
	switch e := e.(type) {
	case *ast.ParenExpr:
		return t.exprPath(e.X, k, loops)
	case *ast.StarExpr:
		return t.exprPath(e.X, k, loops)
	case *ast.SliceExpr:
		return t.exprPath(e.X, k, loops)
	case *ast.UnaryExpr:
		if e.Op == token.AND {
			return t.exprPath(e.X, k, loops)
		}
	case *ast.SelectorExpr:
		steps, err := t.exprPath(e.X, k, loops)
		return append(steps, newPathStep('.', e.Sel.Name)), err
	case *ast.CallExpr:
		if sel, ok := e.Fun.(*ast.SelectorExpr); ok && len(e.Args) == 0 {
			steps, err := t.exprPath(sel.X, k, loops)
			return append(steps, newPathStep('(', sel.Sel.Name)), err
		}
	case *ast.IndexExpr:
		if index, ok := e.Index.(*ast.Ident); ok {
			for j := k - 1; j >= 0; j-- {
				loop, err := gosrc.ParseFor(loops[j].Expression.Value)
				if err == nil && loop.Index == index.Name && types.ExprString(e.X) == loop.Range {
					steps, err := t.rowPath(j, loops)
					return slices.Clone(steps), err // the outer row's element, by its index
				}
			}
		}
	case *ast.Ident:
		if len(t.params) > 1 && e.Name == t.params[1].Name {
			return nil, nil
		}
		for j := k - 1; j >= 0; j-- {
			if loop, err := gosrc.ParseFor(loops[j].Expression.Value); err == nil && loop.Value == e.Name {
				steps, err := t.rowPath(j, loops)
				return slices.Clone(steps), err
			}
		}
	}
	return nil, errNoPath
}

// rowAt returns the lv of loop k's row, a chain of With calls.
func (t liveTemplate) rowAt(k int, loops []*parser.ForExpression) (string, error) {
	steps, err := t.rowPath(k, loops)
	return withSteps(t.lv, steps), err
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
// or with a recorded receiver's lv. form is the field the element's for names, or empty.
func desugarHandlers(e *parser.Element, form, lv string, t liveTemplate, pkg gosrc.Package, recv *receivers, loops []*parser.ForExpression) error {
	attrs, err := desugarAttrs(e.Attributes, e.Name, form, lv, t, pkg, recv, loops)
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
func desugarAttrs(list []parser.Attribute, element, form, lv string, t liveTemplate, pkg gosrc.Package, recv *receivers, loops []*parser.ForExpression) ([]parser.Attribute, error) {
	var attrs []parser.Attribute
	for _, a := range list {
		attrs = append(attrs, a)
		if c, ok := a.(*parser.ConditionalAttribute); ok {
			then, err := desugarAttrsInScope(c.Then, element, form, lv, t, pkg, recv, loops)
			if err != nil {
				return nil, err
			}
			orElse, err := desugarAttrsInScope(c.Else, element, form, lv, t, pkg, recv, loops)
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
			key, err := handlerKey(element, x.Key.String(), x.Expression.Value, form)
			if err != nil {
				return nil, err
			}
			x.Expression.Value = desugarOnCall(on, key, x.Expression.Value)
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
		key, err := handlerKey(element, x.Key.String(), call.Fun, form)
		if err != nil {
			return nil, err
		}
		x.Expression.Value = desugarOnCall(on, key, call.Fun)
		for _, v := range values {
			attrs = append(attrs, v)
		}
	}
	return attrs, nil
}

// desugarAttrsInScope rewrites an attribute branch in a separate receiver-recording scope.
func desugarAttrsInScope(list []parser.Attribute, element, form, lv string, t liveTemplate, pkg gosrc.Package, recv *receivers, loops []*parser.ForExpression) ([]parser.Attribute, error) {
	recv.push()
	defer recv.pop()
	return desugarAttrs(list, element, form, lv, t, pkg, recv, loops)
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

// handlerKey returns the key of a handler's method, with the form field its event decodes.
//
//	<b phx-click={ c.Inc }>                           Inc
//	<form for={ s.Profile } phx-submit={ s.Save }>    Save?for=Profile
//	<form phx-change={ s.MyForm.Validate }>           Validate?for=MyForm
func handlerKey(element, attr, method, form string) (string, error) {
	sel, err := gosrc.ParseSelector(method)
	if err != nil || sel.Ptr {
		return "", fmt.Errorf("%s: want a method of the template's state, of a form field in it, or of a loop's element", method)
	}
	field, err := decodedField(element, strings.TrimPrefix(attr, "phx-"), strings.Join(sel.Path[1:], "."), form)
	if err != nil {
		return "", fmt.Errorf("%s: %w", method, err)
	}
	return livegen.EntryKey(sel.Sel, field)
}

// decodedField returns the form field a handler's event decodes, or empty.
//
//	<form for={ s.Profile } phx-submit={ s.Save }>    Profile, from for
//	<form phx-change={ s.MyForm.Validate }>           MyForm, the method's own field
//	<button phx-click={ s.MyForm.Validate }>          empty, not a form's change or submit
func decodedField(element, event, own, form string) (string, error) {
	if element != "form" || (event != "change" && event != "submit") {
		return "", nil
	}
	if form != "" && own != "" && own != form {
		return "", fmt.Errorf("for names %s, but the handler is a method of %s", form, own)
	}
	if form != "" {
		return form, nil
	}
	return own, nil
}

// fieldPath returns a selector's field after its receiver, Profile for s.Profile, or empty.
func fieldPath(selector string) string {
	sel, err := gosrc.ParseSelector(selector)
	if err != nil {
		return ""
	}
	return strings.Join(append(sel.Path[1:], sel.Sel), ".")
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

// desugarWithID gives a live call its state's path, qualified by a written WithID, or keeps lv for the state itself.
func desugarWithID(expr string, t liveTemplate) (string, error) {
	var err error
	out := gosrc.EditCallArg(expr, 0, func(call gosrc.Call, first string) string {
		qualifier, written := writtenID(first, t.lv)
		if first != t.lv && !written || len(call.Args) < 2 {
			return first
		}
		path, pathErr := desugarStatePath(call, t, t.stateName())
		if pathErr != nil {
			err = pathErr
			return first
		}
		if written {
			return path + ".WithID(" + qualifier + ")"
		}
		return path
	})
	return out, err
}

// writtenID returns the argument of a written lv.WithID call.
func writtenID(expr, lv string) (string, bool) {
	call, err := gosrc.ParseCall(expr)
	if err != nil || call.Fun != lv+".WithID" || len(call.Args) != 1 {
		return "", false
	}
	return call.Args[0], true
}

// desugarRowID gives a row call its row's path and the element's field path, or the state's own path.
func desugarRowID(expr string, t liveTemplate, loops []*parser.ForExpression) (string, error) {
	var err error
	out := gosrc.EditCallArg(expr, 0, func(call gosrc.Call, first string) string {
		if first != t.lv {
			return first // a written id, which the bennu CLI rejects in a row
		}
		row, path := len(loops)-1, ""
		if len(call.Args) > 1 {
			k, fields, ok := t.elementPath(call.Args[1], loops)
			if !ok {
				var path string
				path, err = desugarStatePath(call, t, t.stateName()+" or from a loop's element")
				return path
			}
			row, path = k, fields
		}
		at, rowErr := t.rowAt(row, loops)
		if rowErr != nil {
			err = rowErr
			return first
		}
		return withSteps(at, fieldSteps(path))
	})
	return out, err
}

// desugarStatePath writes a call's lv with its state's own path, or keeps lv for the state itself.
func desugarStatePath(call gosrc.Call, t liveTemplate, from string) (string, error) {
	steps, ok := t.argPath(call.Args[1])
	if !ok {
		return t.lv, fmt.Errorf("@%s: %s is not a field path from %s, so no id can name it", call.Fun, call.Args[1], from)
	}
	if len(steps) == 0 {
		return t.lv, nil // the caller's own state, under the caller's id
	}
	return withSteps(t.lv, steps), nil
}

// formScope is a form element's field and its form struct.
type formScope struct {
	field string            // the form's field, as a selector: s.Profile
	form  formstruct.Struct // the field's type, a form struct
}

func newFormScope(field string, form formstruct.Struct) formScope {
	return formScope{field: field, form: form}
}

// desugarForm writes a form's livegen.For call with its sync, and returns its scope.
//
//	<form for={ s.Profile }>   livegen.For(lv, &s.Profile, _form.Sync): a field of the state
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
	x.Expression.Value = desugarForCall(t.lv, field)
	return newFormScope(field, form), true, nil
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
