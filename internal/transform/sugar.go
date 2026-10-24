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

// Sugar writes lv into handlers and ids into live calls.
func Sugar(tf *parser.TemplateFile, pkg gosrc.Package, structs formstruct.Structs) error {
	return named("sugar", sugar(tf, pkg, structs))
}

// sugar desugars every template of the file.
func sugar(tf *parser.TemplateFile, pkg gosrc.Package, structs formstruct.Structs) error {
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
}

// templateWalk holds one template's state across the walk of its nodes.
type templateWalk struct {
	t       *templateScope
	cur     scope // the scope of the walked node
	pkg     gosrc.Package
	structs formstruct.Structs
}

// desugarTemplate desugars one template's handlers, forms and live calls,
// then declares its receivers' lv first:
//
//	templ p(lv bennu.Ctx, s *S) { <b phx-click={ s.Stats.Hit }>x</b> }
//
// gains {{ _lv_1 := lv.WithField("Stats") }} before the <b>.
func desugarTemplate(n *parser.HTMLTemplate, imports []gosrc.Import, pkg gosrc.Package, structs formstruct.Structs) error {
	t := newTemplateScope(n, imports)
	w := &templateWalk{t: t, cur: t, pkg: pkg, structs: structs}
	if err := n.Visit(w.visitor()); err != nil {
		return err
	}
	n.Children = slices.Insert(n.Children, 0, t.lvDeclarations(n.Expression.Range)...)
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
			if err := w.inBranch(*nodes, v); err != nil {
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
			if err := w.inBranch(c.Children, v); err != nil {
				return err
			}
		}
		return nil
	}
	walkFor := v.ForExpression
	// A row, with its receivers' lv declared after the key, before the row's element:
	//
	//	for _, it := range s.Items {
	//		{{ /* key */ _key3_5 := it.ID }}
	//		<li phx-click={ it.Bump }>x</li>
	//	}
	//
	// gains, before the <li>:
	//
	//	{{ _lv_1 := lv.WithField("Items").WithKey(_key3_5) }}
	v.ForExpression = func(n *parser.ForExpression) error {
		outer := w.cur
		row := newRowScope(outer, n, w.pkg)
		w.cur = row
		defer func() { w.cur = outer }()
		if err := walkFor(n); err != nil {
			return err
		}
		return declareRowLvs(row)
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
		form, err := desugarForm(n, w.cur, w.pkg, w.structs)
		if err != nil {
			return err
		}
		field := ""
		if form != nil {
			field = fieldPath(form.field)
		}
		if err := desugarHandlers(n, field, w.t.lv, w.cur, w.pkg); err != nil {
			return err
		}
		if around := w.cur.form(); around != nil {
			if err := desugarValue(n, around); err != nil {
				return err
			}
		}
		if form != nil {
			outer := w.cur
			w.cur = form
			defer func() { w.cur = outer }()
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
		case w.cur.row() != nil:
			value, err := desugarRowID(n.Expression.Value, w.cur)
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

// inBranch visits a branch's nodes in a scope of their own.
func (w *templateWalk) inBranch(nodes []parser.Node, v *visitor.Visitor) error {
	outer := w.cur
	w.cur = newBranchScope(outer)
	defer func() { w.cur = outer }()
	for _, n := range nodes {
		if err := n.Visit(v); err != nil {
			return err
		}
	}
	return nil
}

// templateScope is the walked template's lv, bennu name and parameters, the root of its scopes.
type templateScope struct {
	lv      string
	bennu   string // the file's name for the bennu package
	params  []gosrc.Param
	keys    map[string]*parser.ForExpression // each collection's first keyed loop
	vars    receiverVars                     // the variables of the state's fields' receivers
	lvCount int                              // the receiver variables numbered so far
	records map[string]bool                  // the receiver variables recorded at the top level
}

// newTemplateScope opens a template's scope with its lv, bennu name and parameters,
// or a plain template's for a malformed signature.
func newTemplateScope(n *parser.HTMLTemplate, imports []gosrc.Import) *templateScope {
	s := &templateScope{keys: map[string]*parser.ForExpression{}, vars: newReceiverVars(), records: map[string]bool{}}
	t, err := templsrc.ParseTemplate(n, imports)
	if err != nil {
		return s
	}
	s.lv, _ = t.Lv()
	s.bennu, s.params = t.BennuName(), t.Params
	return s
}

// scope is one level of a template's names: the template, a loop's row, a branch or a form.
type scope interface {
	template() *templateScope          // the chain's root
	row() *rowScope                    // the innermost row at or above this level, nil outside loops
	form() *formScope                  // the innermost form at or above this level, nil outside forms
	parent() scope                     // nil for the template
	lookup(name string) (symbol, bool) // a name declared at this level
	recorded() map[string]bool         // the receiver variables recorded at this level, nil for a form
}

// resolve finds the symbol a name stands for, at the innermost level that declares it.
func resolve(s scope, name string) (symbol, bool) {
	for ; s != nil; s = s.parent() {
		if sym, ok := s.lookup(name); ok {
			return sym, true
		}
	}
	return symbol{}, false
}

// symbol is what a name stands for in a template.
type symbol struct {
	kind   symbolKind
	typ    gosrc.TypeRef // the name's type, once typErr is nil
	typErr error         // why the sugar has no type for the name
	row    *rowScope     // the row of an element or an index
}

// symbolKind tells a template's parameters from a loop's variables.
type symbolKind int

const (
	paramSymbol   symbolKind = iota // a template parameter other than the state
	stateSymbol                     // the template's state parameter
	elementSymbol                   // a loop's element
	indexSymbol                     // a loop's index
)

func (t *templateScope) template() *templateScope  { return t }
func (t *templateScope) row() *rowScope            { return nil }
func (t *templateScope) form() *formScope          { return nil }
func (t *templateScope) parent() scope             { return nil }
func (t *templateScope) recorded() map[string]bool { return t.records }

// lookup finds a template parameter, the state among them.
func (t *templateScope) lookup(name string) (symbol, bool) {
	i := slices.IndexFunc(t.params, func(p gosrc.Param) bool { return p.Name == name })
	switch {
	case i < 0:
		return symbol{}, false
	case i == 1:
		return symbol{kind: stateSymbol, typ: t.params[i].Type}, true
	}
	return symbol{kind: paramSymbol, typ: t.params[i].Type}, true
}

// rowScope is a loop's row: its variables, and its path from the state.
type rowScope struct {
	up         scope
	loop       *parser.ForExpression
	header     gosrc.For       // the loop's index, element and range, once parsed
	elem       gosrc.TypeRef   // the element's type, once elemErr is nil
	elemErr    error           // why the sugar has no type for the element
	steps      []pathStep      // the range's path, then the key, once pathErr is nil
	collection string          // the range's path with empty keys, for the key check
	root       *rowScope       // the row whose element the range starts at, nil for the state
	pathErr    error           // why the rows have no path
	checked    bool            // the key check passed
	vars       receiverVars    // the variables of the receivers in the row
	records    map[string]bool // the receiver variables recorded in the row
}

// newRowScope opens a loop's row inside up, with the row's path and the element's type.
//
//	for _, c := range r.Cells   in r's row: Rows[_key4_6].Cells[_key7_7], root r
func newRowScope(up scope, f *parser.ForExpression, pkg gosrc.Package) *rowScope {
	r := &rowScope{up: up, loop: f, vars: newReceiverVars(), records: map[string]bool{}}
	header := f.Expression.Value
	loop, err := gosrc.ParseFor(header)
	if err != nil {
		r.elemErr = err
		r.pathErr = fmt.Errorf("for %s: not a range over a collection, so no id can name its rows", header)
		return r
	}
	r.header = loop
	r.elem, r.elemErr = elementType(r, pkg)
	steps, root, err := rangeSteps(loop.Range, up)
	_, key, _, keyed := rowKey(f)
	switch {
	case errors.Is(err, errNoPath):
		r.pathErr = fmt.Errorf("for %s: %s is not a field path from %s or from an outer loop's element, so no id can name its rows", header, loop.Range, up.template().stateName())
	case err != nil:
		r.pathErr = err // an outer loop's rows have no path
	case !keyed:
		r.pathErr = fmt.Errorf("for %s: the row declares no key, so no id can name its rows", header)
	default:
		r.collection, r.root = staticText(steps), root
		r.steps = append(steps, newPathStep('[', key))
	}
	return r
}

func (r *rowScope) template() *templateScope  { return r.up.template() }
func (r *rowScope) row() *rowScope            { return r }
func (r *rowScope) form() *formScope          { return r.up.form() }
func (r *rowScope) parent() scope             { return r.up }
func (r *rowScope) recorded() map[string]bool { return r.records }

// lookup finds the loop's element or index.
func (r *rowScope) lookup(name string) (symbol, bool) {
	switch {
	case name == "" || name == "_":
		return symbol{}, false
	case name == r.header.Value:
		return symbol{kind: elementSymbol, typ: r.elem, typErr: r.elemErr, row: r}, true
	case name == r.header.Index:
		return symbol{kind: indexSymbol, typErr: fmt.Errorf("%s is a loop's index", name), row: r}, true
	}
	return symbol{}, false
}

// rowPath returns the steps to the row's element: its range's path, then its key.
// The first call checks the key, after the key of the row at the start of the range.
func (r *rowScope) rowPath() ([]pathStep, error) {
	if r.pathErr != nil {
		return nil, r.pathErr
	}
	if !r.checked {
		if r.root != nil {
			if _, err := r.root.rowPath(); err != nil {
				return nil, err
			}
		}
		if err := r.template().checkKey(r.loop, r.header, r.collection); err != nil {
			return nil, err
		}
		r.checked = true
	}
	return r.steps, nil
}

// lv returns the row's lv, a chain of With calls on the template's lv.
func (r *rowScope) lv() (string, error) {
	steps, err := r.rowPath()
	return withSteps(r.template().lv, steps), err
}

// elementSteps returns the steps to the row's element, and the row, without checking its key.
func (r *rowScope) elementSteps() ([]pathStep, *rowScope, error) {
	return slices.Clone(r.steps), r, r.pathErr
}

// branchScope is an if's, a switch's or a conditional attribute's branch.
type branchScope struct {
	up      scope
	records map[string]bool // the receiver variables recorded in the branch
}

func newBranchScope(up scope) *branchScope {
	return &branchScope{up: up, records: map[string]bool{}}
}

func (b *branchScope) template() *templateScope     { return b.up.template() }
func (b *branchScope) row() *rowScope               { return b.up.row() }
func (b *branchScope) form() *formScope             { return b.up.form() }
func (b *branchScope) parent() scope                { return b.up }
func (b *branchScope) lookup(string) (symbol, bool) { return symbol{}, false }
func (b *branchScope) recorded() map[string]bool    { return b.records }

// declareRowLvs inserts the row's context declarations after the key's declaration, before the row's element.
func declareRowLvs(row *rowScope) error {
	f := row.loop
	decls, err := row.lvDeclarations(f.Expression.Range)
	if err != nil || len(decls) == 0 {
		return err
	}
	at, _, _, _ := rowKey(f)
	for at < len(f.Children) {
		if _, isElement := f.Children[at].(*parser.Element); isElement {
			break
		}
		at++
	}
	f.Children = slices.Insert(f.Children, at, decls...)
	return nil
}

// checkKey keeps one key per collection, so a row's id names one element.
func (t *templateScope) checkKey(f *parser.ForExpression, loop gosrc.For, collection string) error {
	key, norm, ok := loopKey(f, loop)
	if !ok {
		return nil // a row without a key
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
	_, _, key, ok = rowKey(f)
	if !ok {
		return "", "", false
	}
	key = strings.TrimSpace(key)
	e, err := goparser.ParseExpr(key)
	if err != nil {
		return key, key, true
	}
	renameLoopVars(e, loop)
	return key, types.ExprString(e), true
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

// rangeSteps returns the steps to a range's collection, and the row it starts at.
func rangeSteps(rangeOf string, sc scope) ([]pathStep, *rowScope, error) {
	e, err := goparser.ParseExpr(rangeOf)
	if err != nil {
		return nil, nil, errNoPath
	}
	return exprSteps(e, sc)
}

// argPath returns a state argument's field steps, none for the state itself, false for no path.
func (t *templateScope) argPath(arg string) ([]pathStep, bool) {
	e, err := goparser.ParseExpr(arg)
	if err != nil {
		return nil, false
	}
	steps, _, err := exprSteps(e, t)
	if err != nil || slices.ContainsFunc(steps, func(s pathStep) bool { return s.mark == '(' }) {
		return nil, false // a method's result may be another object on each call
	}
	return steps, true
}

// stateName returns the name of the template's state parameter, for a message.
func (t *templateScope) stateName() string {
	if len(t.params) < 2 {
		return "the template's state"
	}
	return t.params[1].Name
}

// errNoPath reports an expression without a path in the state.
var errNoPath = errors.New("no path in the state")

// exprSteps reads an expression's steps through slices, parentheses, & and *, with the
// row whose element the path starts at, nil for the state. It checks no key.
func exprSteps(e ast.Expr, sc scope) ([]pathStep, *rowScope, error) {
	switch e := e.(type) {
	case *ast.ParenExpr:
		return exprSteps(e.X, sc)
	case *ast.StarExpr:
		return exprSteps(e.X, sc)
	case *ast.SliceExpr:
		return exprSteps(e.X, sc)
	case *ast.UnaryExpr:
		if e.Op == token.AND {
			return exprSteps(e.X, sc)
		}
	case *ast.SelectorExpr:
		steps, root, err := exprSteps(e.X, sc)
		return append(steps, newPathStep('.', e.Sel.Name)), root, err
	case *ast.CallExpr:
		if sel, ok := e.Fun.(*ast.SelectorExpr); ok && len(e.Args) == 0 {
			steps, root, err := exprSteps(sel.X, sc)
			return append(steps, newPathStep('(', sel.Sel.Name)), root, err
		}
	case *ast.IndexExpr:
		if index, ok := e.Index.(*ast.Ident); ok {
			if sym, ok := resolve(sc, index.Name); ok && sym.kind == indexSymbol && types.ExprString(e.X) == sym.row.header.Range {
				return sym.row.elementSteps() // the outer row's element, by its index
			}
		}
	case *ast.Ident:
		if sym, ok := resolve(sc, e.Name); ok {
			switch sym.kind {
			case stateSymbol:
				return nil, nil, nil
			case elementSymbol:
				return sym.row.elementSteps()
			}
		}
	}
	return nil, nil, errNoPath
}

// startsAtName reports whether a selector without & starts at a template parameter or a loop's element.
func startsAtName(selector string, sc scope) bool {
	sel, err := gosrc.ParseSelector(selector)
	if err != nil || sel.Ptr {
		return false
	}
	sym, ok := resolve(sc, sel.Path[0])
	return ok && sym.kind != indexSymbol
}

// desugarHandlers rewrites the element's handler attributes to livegen.On calls with lv,
// or with a recorded receiver's lv. form is the field the element's for names, or empty.
func desugarHandlers(e *parser.Element, form, lv string, sc scope, pkg gosrc.Package) error {
	attrs, err := desugarAttrs(e.Attributes, e.Name, form, lv, sc, pkg)
	if err != nil {
		return err
	}
	e.Attributes = attrs
	return nil
}

// desugarAttrs rewrites the handler attributes of a list and of its conditional attributes.
func desugarAttrs(list []parser.Attribute, element, form, lv string, sc scope, pkg gosrc.Package) ([]parser.Attribute, error) {
	t := sc.template()
	var attrs []parser.Attribute
	for _, a := range list {
		attrs = append(attrs, a)
		if c, ok := a.(*parser.ConditionalAttribute); ok {
			then, err := desugarAttrs(c.Then, element, form, lv, newBranchScope(sc), pkg)
			if err != nil {
				return nil, err
			}
			orElse, err := desugarAttrs(c.Else, element, form, lv, newBranchScope(sc), pkg)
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
		if err != nil || !startsAtName(call.Fun, sc) {
			on, err := handlerLv(x.Expression.Value, lv, sc, pkg)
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
		if len(call.Args) == 0 {
			return nil, fmt.Errorf("%s: write the method alone, %s, or a call with every argument", x.Expression.Value, call.Fun)
		}
		values, err := desugarValueAttributes(x, call.Fun, call.Args, sc, pkg)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", x.Expression.Value, err)
		}
		for _, v := range values {
			if hasAttribute(list, v.Key.String()) {
				return nil, fmt.Errorf("%s: an argument to the event handler method %s produces a duplicate value attribute %s", x.Expression.Value, call.Fun, v.Key.String())
			}
		}
		on, err := handlerLv(call.Fun, lv, sc, pkg)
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

// handlerLv selects a recorded receiver's context for a handler's livegen.On call, or lv.
func handlerLv(method, lv string, sc scope, pkg gosrc.Package) (string, error) {
	rec, ok, err := recordedReceiver(method, sc, pkg)
	if err != nil {
		return "", err
	}
	if ok {
		return siteLv(sc, rec), nil
	}
	return lv, nil
}

// desugarValueAttributes returns a phx-value attribute for each argument of a handler call, the method's lv excluded.
func desugarValueAttributes(x *parser.ExpressionAttribute, method string, args []string, sc scope, pkg gosrc.Package) ([]*parser.ExpressionAttribute, error) {
	params, ok := methodParams(method, sc, pkg)
	if !ok {
		return nil, fmt.Errorf("cannot find the parameters of %s in the package", method)
	}
	if len(args) != len(params) {
		return nil, fmt.Errorf("%s takes %d arguments, not %d", method, len(params), len(args))
	}
	var attrs []*parser.ExpressionAttribute
	text, from := x.Expression.Value, len(method)
	for i, arg := range args {
		offset := from + strings.Index(text[from:], arg)
		from = offset + len(arg)
		if templsrc.IsCtx(params[i]) {
			continue
		}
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

// methodParams resolves a method's parameters, its lv included.
func methodParams(method string, sc scope, pkg gosrc.Package) ([]gosrc.Param, bool) {
	sel, err := gosrc.ParseSelector(method)
	if err != nil || sel.Ptr {
		return nil, false
	}
	root, ok := rootType(sel.Path[0], sc)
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
	return sig.Params, true
}

// rootType resolves a selector's first name: a template parameter, or a loop's element.
func rootType(name string, sc scope) (gosrc.TypeRef, bool) {
	sym, ok := resolve(sc, name)
	if !ok || sym.typErr != nil {
		return gosrc.TypeRef{}, false
	}
	return sym.typ, true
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
func desugarWithID(expr string, t *templateScope) (string, error) {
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
func desugarRowID(expr string, sc scope) (string, error) {
	t := sc.template()
	if sc.row() == nil {
		return desugarWithID(expr, t) // no row around the call
	}
	var err error
	out := gosrc.EditCallArg(expr, 0, func(call gosrc.Call, first string) string {
		if first != t.lv {
			return first // a written id, which the bennu CLI rejects in a row
		}
		row, path := sc.row(), ""
		if len(call.Args) > 1 {
			r, fields, ok := elementOf(call.Args[1], sc)
			if !ok {
				var path string
				path, err = desugarStatePath(call, t, t.stateName()+" or from a loop's element")
				return path
			}
			row, path = r, fields
		}
		at, rowErr := row.lv()
		if rowErr != nil {
			err = rowErr
			return first
		}
		return withSteps(at, fieldSteps(path))
	})
	return out, err
}

// desugarStatePath writes a call's lv with its state's own path, or keeps lv for the state itself.
func desugarStatePath(call gosrc.Call, t *templateScope, from string) (string, error) {
	steps, ok := t.argPath(call.Args[1])
	if !ok {
		return t.lv, fmt.Errorf("@%s: %s is not a field path from %s, so no id can name it", call.Fun, call.Args[1], from)
	}
	if len(steps) == 0 {
		return t.lv, nil // the caller's own state, under the caller's id
	}
	return withSteps(t.lv, steps), nil
}

// formScope is a form element's field and its form struct, the scope of the form's children.
type formScope struct {
	up         scope
	field      string            // the form's field, as a selector: s.Profile
	formStruct formstruct.Struct // the field's type, a form struct
}

func newFormScope(up scope, field string, form formstruct.Struct) *formScope {
	return &formScope{up: up, field: field, formStruct: form}
}

func (f *formScope) template() *templateScope     { return f.up.template() }
func (f *formScope) row() *rowScope               { return f.up.row() }
func (f *formScope) form() *formScope             { return f }
func (f *formScope) parent() scope                { return f.up }
func (f *formScope) lookup(string) (symbol, bool) { return symbol{}, false }
func (f *formScope) recorded() map[string]bool    { return nil }

// desugarForm writes a form's livegen.For call with its sync, and returns its scope, nil for no form.
//
//	<form for={ s.Profile }>   livegen.For(lv, &s.Profile, _form.Sync): a field of the state
//	<form for={ t.Edit }>      livegen.For(lv, &t.Edit, _form.Sync): a field of a loop's element
func desugarForm(e *parser.Element, sc scope, pkg gosrc.Package, structs formstruct.Structs) (*formScope, error) {
	x := forAttribute(e)
	if x == nil {
		return nil, nil
	}
	if call, err := gosrc.ParseCall(x.Expression.Value); err == nil && strings.HasSuffix(call.Fun, ".For") {
		if field := forField(call); field != "" {
			return nil, fmt.Errorf("for={ %s }: reference an object with embedded form.Form, for={ %s }", x.Expression.Value, field)
		}
		return nil, fmt.Errorf("for={ %s }: reference an object with embedded form.Form", x.Expression.Value)
	}
	field, form, ok, err := formField(x.Expression.Value, sc, pkg, structs)
	if err != nil {
		return nil, fmt.Errorf("for={ %s }: %w", x.Expression.Value, err)
	}
	if !ok {
		return nil, nil
	}
	x.Expression.Value = desugarForCall(sc.template().lv, field)
	return newFormScope(sc, field, form), nil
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
func formField(expr string, sc scope, pkg gosrc.Package, structs formstruct.Structs) (string, formstruct.Struct, bool, error) {
	sel, err := gosrc.ParseSelector(expr)
	if err != nil || sel.Ptr || len(sel.Path) == 0 {
		return "", formstruct.Struct{}, false, nil
	}
	root, ok := rootType(sel.Path[0], sc)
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
func desugarValue(e *parser.Element, form *formScope) error {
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
func (f *formScope) desugarValues(list []parser.Attribute) error {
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
func (f *formScope) text(expr string) (string, bool, error) {
	sel, err := gosrc.ParseSelector(expr)
	if err != nil || sel.Ptr || strings.Join(sel.Path, ".") != f.field {
		return "", false, nil
	}
	fd, tagged := f.formStruct.Fields().ByName(sel.Sel)
	switch {
	case tagged && fd.IsList():
		return "", false, nil // a list's boxes read the field
	case tagged:
		return desugarTextCall(f.field, fd.InputName), true, nil
	case slices.ContainsFunc(f.formStruct.Type().Fields(), func(g gosrc.Field) bool { return g.Name == sel.Sel }):
		return "", false, fmt.Errorf("value={ %s }: %s has no form tag, so the form reads no input into it", expr, sel.Sel)
	}
	return "", false, nil
}
