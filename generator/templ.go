// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"errors"
	"fmt"
	"maps"
	"path"
	"reflect"
	"slices"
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
	codes   []codeBlock
	keys    map[*parser.ForExpression]bool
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
		return templ, fmt.Errorf("template %s: %w", name, errPlainTemplate)
	}
	m := newMarkupParser(templ.params[0].Name, stateName(templ.params), outsideParams(templ.params))
	if err := m.parse(t.Children, nil); err != nil {
		return templ, fmt.Errorf("template %s: %w", templ.name, err)
	}
	templ.statics, templ.slots, templ.sources, templ.codes = m.done()
	templ.keys = m.keys

	return templ, nil
}

// errPlainTemplate marks a template without live.Ctx first, a plain templ template.
var errPlainTemplate = errors.New("the first parameter is not live.Ctx")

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
	// lv is the name of the template's lv parameter.
	lv string
	// state is the name of the template's state parameter, empty without one.
	state string
	// outside holds the names of lv and of the parameters after the state.
	outside []string
	// locals holds the names declared by the template's Go code blocks.
	locals []string
	// row is set while the parser reads a loop body.
	row bool
	// keys holds the keyed loops, and checks the key checks put into their bodies.
	keys    map[*parser.ForExpression]bool
	checks  map[parser.Node]bool
	statics []string
	slots   []slot
	sources []sourceElement
	codes   []codeBlock
	cur     strings.Builder
}

// newMarkupParser returns a parser for a template's lv, state and outside names.
func newMarkupParser(lv, state string, outside []string) markupParser {
	return markupParser{lv: lv, state: state, outside: outside, keys: map[*parser.ForExpression]bool{}, checks: map[parser.Node]bool{}}
}

// stateName returns the name of the state parameter, the one after lv, or nothing.
func stateName(params []gosrc.Param) string {
	if len(params) < 2 {
		return ""
	}
	return params[1].Name
}

// outsideParams returns the names of lv and of the parameters after the state.
func outsideParams(params []gosrc.Param) []string {
	var names []string
	for i, p := range params {
		if i != 1 {
			names = append(names, p.Name)
		}
	}
	return names
}

func (mp *markupParser) append(s string) { mp.cur.WriteString(s) }

// openSlot closes the current static and adds the slot after it.
func (mp *markupParser) openSlot(s slot) {
	mp.statics = append(mp.statics, mp.cur.String())
	mp.cur.Reset()
	mp.slots = append(mp.slots, s)
}

// done closes the last static and returns the parse.
func (mp *markupParser) done() ([]string, []slot, []sourceElement, []codeBlock) {
	return append(mp.statics, mp.cur.String()), mp.slots, mp.sources, mp.codes
}

// parse consumes nodes into the statics and rejects unsupported kinds.
func (mp *markupParser) parse(nodes []parser.Node, next parser.Node) error {
	for i, n := range nodes {
		after := next
		for _, later := range nodes[i+1:] {
			if _, ok := later.(*parser.Whitespace); !ok {
				after = later
				break
			}
		}
		switch n := n.(type) {
		case *parser.Element:
			styles := mp.openStyleSlots(n)
			scripts := mp.openScriptsSlot(n)
			mp.append("<" + n.Name)
			el, err := mp.parseSourceElement(n, styles, scripts)
			if err != nil {
				return err
			}
			if len(el.refs) > 0 {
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
		case *parser.RawElement:
			if err := mp.parseRawElement(n.Name, n.Attributes, n.Contents); err != nil {
				return err
			}
		case *parser.ScriptElement:
			contents, err := scriptText(n)
			if err != nil {
				return err
			}
			if err := mp.parseRawElement("script", n.Attributes, contents); err != nil {
				return err
			}
		case *parser.DocType:
			mp.append("<!doctype " + n.Value + ">")
		case *parser.HTMLComment:
			mp.append("<!--" + n.Contents + "-->")
		case *parser.GoComment:
			continue // templ writes nothing for a Go comment
		case *parser.CallTemplateExpression:
			return fmt.Errorf("{! %s } is templ's deprecated call syntax: use @%s, or run templ fmt", n.Expression.Value, n.Expression.Value)
		case *parser.GoCode:
			if mp.checks[n] {
				continue // a key check, for templ's render alone
			}
			if err := mp.consumeCode(n); err != nil {
				return err
			}
			continue // templ writes nothing for a code block
		case *parser.ForExpression:
			if err := mp.consumeFor(n, after); err != nil {
				return err
			}
		case *parser.Text:
			mp.append(n.Value)
		case *parser.StringExpression:
			mp.openSlot(newTextSlot(excerptOf(n.Expression)))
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

// codeBlock is a template's Go code block and the index of the next slot.
type codeBlock struct {
	excerpt
	before int
}

func newCodeBlock(code excerpt, before int) codeBlock {
	return codeBlock{excerpt: code, before: before}
}

// consumeCode records a Go code block, to run before the next slot.
func (mp *markupParser) consumeCode(n *parser.GoCode) error {
	if strings.TrimSpace(n.Expression.Value) == "" {
		return nil
	}
	if mp.row {
		branch, err := gosrc.HasBranch(n.Expression.Value)
		if err != nil {
			return fmt.Errorf("{{ %s }}: %w", n.Expression.Value, err)
		}
		if branch && (mp.cur.Len() > 0 || len(mp.slots) > 0) {
			return fmt.Errorf("{{ %s }}: a break or continue after the row's first markup, which templ has written by then", n.Expression.Value)
		}
	}
	names, err := gosrc.DeclaredNames(n.Expression.Value)
	if err != nil {
		return fmt.Errorf("{{ %s }}: %w", n.Expression.Value, err)
	}
	mp.locals = append(mp.locals, names...)
	mp.codes = append(mp.codes, newCodeBlock(excerptOf(n.Expression), len(mp.slots)))
	return nil
}

// parseRawElement writes a style or script element, with no style slots for its classes.
func (mp *markupParser) parseRawElement(name string, attrs []parser.Attribute, contents string) error {
	e := &parser.Element{Name: name, Attributes: attrs}
	scripts := mp.openScriptsSlot(e)
	mp.append("<" + name)
	el, err := mp.parseSourceElement(e, nil, scripts)
	if err != nil {
		return err
	}
	if len(el.refs) > 0 {
		mp.sources = append(mp.sources, el)
	}
	mp.append(">" + contents + "</" + name + ">")
	return nil
}

// scriptText returns a script's contents, and rejects a Go expression in them.
func scriptText(n *parser.ScriptElement) (string, error) {
	var text strings.Builder
	for _, c := range n.Contents {
		if c.GoCode != nil {
			return "", errors.New("<script>: a Go expression is not supported, pass the value in a data attribute")
		}
		text.WriteString(*c.Value)
	}
	return text.String(), nil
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
	case *parser.Text, *parser.StringExpression, *parser.ForExpression:
		return true
	}
	return false
}

// parseDecodeTarget reads the decode target from a form's for attribute, nil without one.
func (mp *markupParser) parseDecodeTarget(e *parser.Element) (*decodeTarget, error) {
	if e.Name != "form" {
		return nil, nil
	}
	for _, a := range e.Attributes {
		attr, ok := a.(*parser.ExpressionAttribute)
		if !ok || attr.Key.String() != "for" || !isFormCall(attr.Expression.Value) {
			continue
		}
		t, err := decodeTargetOf(attr.Expression.Value, mp.lv)
		if err != nil {
			return nil, err
		}
		return &t, nil
	}
	return nil, nil
}

// consumeAttrs writes an element's attributes to the static and returns their bindings.
func (mp *markupParser) consumeAttrs(e *parser.Element, styles []int, scripts int) (map[string]phxValue, []handlerRef, error) {
	values := map[string]phxValue{}
	var refs []handlerRef
	var calls []scriptCall
	target, err := mp.parseDecodeTarget(e)
	if err != nil {
		return nil, nil, fmt.Errorf("<%s> for: %w", e.Name, err)
	}
	for _, a := range e.Attributes {
		switch a := a.(type) {
		case *parser.ConstantAttribute:
			mp.append(" " + a.Key.String() + `="` + a.Value + `"`)
			if key, ok := strings.CutPrefix(a.Key.String(), "phx-value-"); ok {
				values[key] = phxLiteral(a.Value)
			}
		case *parser.BoolConstantAttribute:
			mp.append(" " + a.Key.String())
		case *parser.BoolExpressionAttribute:
			mp.openSlot(newBoolAttrSlot(excerptOf(a.Expression), a.Key.String()))
		case *parser.ExpressionAttribute:
			key := a.Key.String()
			f := excerptOf(a.Expression)
			switch {
			case strings.HasPrefix(key, "phx-value-"):
				mp.openAttrSlot(key, newTextSlot(f))
				values[strings.TrimPrefix(key, "phx-value-")] = phxExpression(f)
			case strings.HasPrefix(key, "phx-"):
				event := strings.TrimPrefix(key, "phx-")
				ref, err := handlerRefOf(e.Name, event, a.Expression.Value, mp.lv, target)
				if err != nil {
					return nil, nil, fmt.Errorf("<%s> %s: %w", e.Name, key, err)
				}
				refs = append(refs, ref)
				mp.openAttrSlot(key, newTextSlot(f))
			case isScriptAttribute(key):
				calls = append(calls, newScriptCall(f, len(mp.slots)))
				mp.openAttrSlot(key, newScriptAttrSlot(f))
			case key == "style":
				mp.openAttrSlot(key, newStyleAttrSlot(f))
			case isURLAttribute(e.Name, key):
				mp.openAttrSlot(key, newURLSlot(f))
			case key == "class" && len(styles) > 0:
				mp.openAttrSlot(key, newClassSlot(mp.lv, f, styles[0]))
				styles = styles[1:]
			default:
				mp.openAttrSlot(key, newTextSlot(f))
			}
		default:
			return nil, nil, fmt.Errorf("<%s>: %T is not supported yet", e.Name, a)
		}
	}
	if scripts >= 0 {
		mp.slots[scripts] = newScriptsSlot(mp.lv, calls[0].excerpt, calls)
	}
	return values, refs, nil
}

// parseSourceElement writes an element's attributes and returns its bindings with decode targets.
func (mp *markupParser) parseSourceElement(e *parser.Element, styles []int, scripts int) (sourceElement, error) {
	values, refs, err := mp.consumeAttrs(e, styles, scripts)
	if err != nil {
		return sourceElement{}, err
	}
	return newSourceElement(e.Name, values, refs), nil
}

// openAttrSlot writes an attribute whose value is a slot, inside its quotes.
func (mp *markupParser) openAttrSlot(key string, s slot) {
	mp.append(" " + key + `="`)
	mp.openSlot(s)
	mp.append(`"`)
}

// openStyleSlots opens a style slot per class expression and returns their indexes.
func (mp *markupParser) openStyleSlots(e *parser.Element) []int {
	var styles []int
	for _, a := range e.Attributes {
		if a, ok := a.(*parser.ExpressionAttribute); ok && a.Key.String() == "class" {
			styles = append(styles, len(mp.slots))
			mp.openSlot(newStyleSlot(excerptOf(a.Expression)))
		}
	}
	return styles
}

// openScriptsSlot opens an element's scripts slot and returns its index, or -1.
func (mp *markupParser) openScriptsSlot(e *parser.Element) int {
	for _, a := range e.Attributes {
		if a, ok := a.(*parser.ExpressionAttribute); ok && isScriptAttribute(a.Key.String()) {
			at := len(mp.slots)
			mp.openSlot(newScriptsSlot(mp.lv, excerptOf(a.Expression), nil))
			return at
		}
	}
	return -1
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

// consumeFor opens a loop slot from the header and the body, a row.
func (mp *markupParser) consumeFor(n *parser.ForExpression, next parser.Node) error {
	header := n.Expression.Value
	f, err := gosrc.ParseFor(header)
	if err != nil {
		return err
	}
	for _, v := range f.Vars {
		if v == mp.state || v == mp.lv {
			return fmt.Errorf("for %s: the loop variable %s shadows the template's parameter", header, v)
		}
	}
	keyed, keyExpr, err := takeKey(withoutEdgeWhitespace(n.Children), header)
	if err != nil {
		return err
	}
	key := excerptOf(keyExpr)
	// the key check is for templ's render, and the row parser skips it
	check := goCode("if err := "+keySet(n)+".Add("+keyExpr.Value+"); err != nil { return err }", keyExpr.Range)
	n.Children = slices.Insert(n.Children, slices.Index(n.Children, parser.Node(keyed)), parser.Node(check))
	mp.checks[check] = true
	mp.keys[n] = true
	nodes := withoutEdgeWhitespace(n.Children)
	row := newMarkupParser(mp.lv, mp.state, mp.outside)
	row.locals = append(slices.Clone(mp.locals), f.Vars...)
	row.row = true
	row.checks = mp.checks
	if el, ok := singleElement(nodes); ok {
		err = row.parseRoot(nodes, el, next)
	} else {
		err = row.parse(nodes, next)
	}
	if err != nil {
		return err
	}
	statics, slots, sources, codes := row.done()
	mp.sources = append(mp.sources, sources...)
	maps.Copy(mp.keys, row.keys)
	mp.openSlot(newLoopSlot(newExcerpt(header, n.Expression.Range.From), f, key, statics, slots, codes))
	return nil
}

// takeKey returns the keyed element and its key, and takes the attribute out.
func takeKey(nodes []parser.Node, header string) (*parser.Element, parser.Expression, error) {
	var keyed *parser.Element
	var keys []parser.Expression
	for _, n := range nodes {
		el, ok := n.(*parser.Element)
		if !ok {
			continue
		}
		for i, a := range el.Attributes {
			switch a := a.(type) {
			case *parser.ConstantAttribute:
				if a.Key.String() == "key" {
					return nil, parser.Expression{}, fmt.Errorf("for %s: the key %q is the same for every row, so write key={ expr }", header, a.Value)
				}
			case *parser.ExpressionAttribute:
				if a.Key.String() == "key" {
					keyed = el
					keys = append(keys, a.Expression)
					el.Attributes = slices.Delete(el.Attributes, i, i+1)
				}
			}
			if len(keys) > 0 && i >= len(el.Attributes) {
				break
			}
		}
	}
	switch len(keys) {
	case 0:
		return nil, parser.Expression{}, fmt.Errorf("for %s: a loop needs key={ expr } on one of its top-level elements", header)
	case 1:
		return keyed, keys[0], nil
	}
	return nil, parser.Expression{}, fmt.Errorf("for %s: two elements have a key, and a row has one", header)
}

// singleElement returns the body's one element, beside code blocks and comments only.
func singleElement(nodes []parser.Node) (*parser.Element, bool) {
	var el *parser.Element
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.Element:
			if el != nil {
				return nil, false
			}
			el = n
		case *parser.GoCode, *parser.GoComment, *parser.Whitespace:
		default:
			return nil, false
		}
	}
	return el, el != nil
}

// parseRoot parses a one-element body, the element as a root tree in one slot.
func (mp *markupParser) parseRoot(nodes []parser.Node, el *parser.Element, next parser.Node) error {
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.GoCode:
			if mp.checks[n] {
				continue
			}
			if err := mp.consumeCode(n); err != nil {
				return err
			}
		case *parser.Element:
			inner := newMarkupParser(mp.lv, mp.state, mp.outside)
			inner.locals = mp.locals
			inner.row = true
			inner.checks = mp.checks
			if err := inner.parse([]parser.Node{n}, nil); err != nil {
				return err
			}
			statics, slots, sources, codes := inner.done()
			mp.sources = append(mp.sources, sources...)
			maps.Copy(mp.keys, inner.keys)
			mp.openSlot(newRootSlot(statics, slots, codes))
			mp.consumeTrailingSpace(el, next)
		}
	}
	return nil
}

// withoutEdgeWhitespace drops the whitespace nodes at both ends of a loop body, as templ does.
func withoutEdgeWhitespace(nodes []parser.Node) []parser.Node {
	isSpace := func(n parser.Node) bool { _, ok := n.(*parser.Whitespace); return ok }
	for len(nodes) > 0 && isSpace(nodes[0]) {
		nodes = nodes[1:]
	}
	for len(nodes) > 0 && isSpace(nodes[len(nodes)-1]) {
		nodes = nodes[:len(nodes)-1]
	}
	return nodes
}
