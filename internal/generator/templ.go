// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
	"github.com/bilus/bennu/internal/transform"
)

// liveTempl is a live template with its parsed markup.
type liveTempl struct {
	templsrc.Template
	statics []string
	slots   []slot
	sources []sourceElement
	codes   []codeBlock
}

func newLiveTempl(t templsrc.Template, statics []string, slots []slot, sources []sourceElement, codes []codeBlock) liveTempl {
	return liveTempl{Template: t, statics: statics, slots: slots, sources: sources, codes: codes}
}

// stateTypeName returns the state type's name, or an empty string without a state parameter.
func (t liveTempl) stateTypeName() string {
	state, err := t.State()
	if err != nil {
		return ""
	}
	return state.Type.Name
}

// parseLiveTemplate parses a live template's markup, and reports a plain template.
func parseLiveTemplate(t templsrc.Template) (liveTempl, error) {
	lv, live := t.Lv()
	if !live {
		return liveTempl{}, fmt.Errorf("template %s: %w", t.Name, errPlainTemplate)
	}
	m := newMarkupParser(lv, stateName(t.Params), outsideParams(t.Params))
	if err := m.parse(t.Node.Children, nil); err != nil {
		return liveTempl{}, fmt.Errorf("template %s: %w", t.Name, err)
	}
	statics, slots, sources, codes := m.done()
	return newLiveTempl(t, statics, slots, sources, codes), nil
}

// errPlainTemplate marks a template without bennu.Ctx first, a plain templ template.
var errPlainTemplate = errors.New("the first parameter is not bennu.Ctx")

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
	// branch marks a parser reading a branch of an if or a switch.
	branch bool
	// spaces is set while the parser reads the body of a branch or a row,
	// where templ keeps an interior whitespace node as a space.
	spaces bool
	// loops holds the loops around the parsed nodes, the outermost first.
	loops []loopScope
	// stream holds the stream the next loop consumes, from the marker before it.
	stream  string
	statics []string
	slots   []slot
	sources []sourceElement
	codes   []codeBlock
	cur     strings.Builder
}

// newMarkupParser returns a parser for a template's lv, state and outside names.
func newMarkupParser(lv, state string, outside []string) markupParser {
	return markupParser{lv: lv, state: state, outside: outside}
}

// stateName returns the name of the state parameter, the one after lv, or nothing.
func stateName(params []gosrc.Param) string {
	if len(params) < 2 {
		return ""
	}
	return params[1].Name
}

// outsideParams returns the names of lv and of the parameters after the state.
//
//	templ p(lv bennu.Ctx, b *B, extra *C)
//	        ^^                 ^^^^^  outside: lv, extra
//	                     ^            the state, left out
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
			el, err := mp.consumeAttrs(n, styles, scripts)
			if err != nil {
				return err
			}
			if len(el.handlers()) > 0 {
				mp.sources = append(mp.sources, el)
			}
			mp.append(">")
			if n.IsVoidElement() {
				break // void elements have no closing tag, and templ writes none
			}
			if err := mp.parseChildren(n.Children); err != nil {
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
			if err := mp.consumeCode(n); err != nil {
				return err
			}
			continue // templ writes nothing for a code block
		case *parser.ForExpression:
			if err := mp.consumeFor(n, after); err != nil {
				return err
			}
		case *parser.IfExpression:
			if err := mp.consumeIf(n, after); err != nil {
				return err
			}
		case *parser.SwitchExpression:
			if err := mp.consumeSwitch(n, after); err != nil {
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
			if mp.spaces && n.Value != "" {
				mp.append(" ")
			}
			continue
		default:
			return fmt.Errorf("%T is not supported yet", n)
		}
		mp.consumeTrailingSpace(n, after)
	}
	return nil
}

// parseBody parses a branch or row with spaces enabled, preserving each
// interior whitespace node as one space, as templ does.
func (mp *markupParser) parseBody(nodes []parser.Node, next parser.Node) error {
	mp.spaces = true
	defer func() { mp.spaces = false }()
	return mp.parse(nodes, next)
}

// parseChildren parses an element's children with spaces disabled, dropping
// whitespace nodes regardless of the surrounding context, as templ does.
func (mp *markupParser) parseChildren(nodes []parser.Node) error {
	spaces := mp.spaces
	mp.spaces = false
	defer func() { mp.spaces = spaces }()
	return mp.parse(nodes, nil)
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
//
//	/* stream */ _ = t.Users                              the next loop's stream, no code block
//	                 ^^^^^^^
//	/* dead render only */ _keys4_6 := livegen.NewKeys()     skipped, the dead render's own code
//	_key4_6 := id                                         in a row: the key as written, and a code block like any other
//	           ^^
//	n := len(s)                                           a code block; n joins the locals
func (mp *markupParser) consumeCode(n *parser.GoCode) error {
	if strings.TrimSpace(n.Expression.Value) == "" {
		return nil
	}
	if strings.HasPrefix(strings.TrimSpace(n.Expression.Value), transform.DeadRenderOnly) {
		return nil // the dead render's own code, see the keys transform
	}
	if stream, ok := transform.StreamExpr(n.Expression.Value); ok {
		mp.stream = stream
		return nil
	}
	ret, err := gosrc.HasReturn(n.Expression.Value)
	if err != nil {
		return fmt.Errorf("{{ %s }}: %w", n.Expression.Value, err)
	}
	if ret {
		return fmt.Errorf("{{ %s }}: a return stops templ's render early, but the tree holds all of the template's markup, so put the markup after the return in an if", n.Expression.Value)
	}
	if mp.row || mp.branch {
		if mp.row {
			if _, ok := transform.KeyExpr(n.Expression.Value, mp.loops[len(mp.loops)-1].key); ok {
				mp.loops[len(mp.loops)-1].keyRead = true
			}
		}
		branch, err := gosrc.HasBranch(n.Expression.Value)
		if err != nil {
			return fmt.Errorf("{{ %s }}: %w", n.Expression.Value, err)
		}
		if branch && mp.row && mp.loops[len(mp.loops)-1].stream != "" {
			return fmt.Errorf("{{ %s }}: a stream row renders every pending insert, so break and continue are rejected", n.Expression.Value)
		}
		if branch && mp.branch && mp.row {
			return fmt.Errorf("{{ %s }}: a break or continue inside an if or a switch in a row, so write the guard as a code block before the row's markup", n.Expression.Value)
		}
		if branch && mp.branch {
			return fmt.Errorf("{{ %s }}: a break or continue inside an if or a switch ends its branch early, so put the markup after it in an if", n.Expression.Value)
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
	el, err := mp.consumeAttrs(e, nil, scripts)
	if err != nil {
		return err
	}
	if len(el.handlers()) > 0 {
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
	case *parser.Text, *parser.StringExpression, *parser.ForExpression, *parser.IfExpression, *parser.SwitchExpression:
		return true
	}
	return false
}

// parseDecodeTarget reads the decode target from a form's for attribute, nil without one.
//
//	<form id="add" for={ bennu.For(lv, u.NewUser) } phx-submit={ u.Add }>
//	                     ^^^^^^^^^^^^^^^^^^^^^^^  the for attribute's bennu.For call
//	                                  ^ ^^^^^^^   the target: receiver u, field NewUser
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
func (mp *markupParser) consumeAttrs(e *parser.Element, styles []int, scripts int) (sourceElement, error) {
	values := phxValues{}
	var refs []handlerRef
	var conds [][2]sourceElement
	var calls []scriptCall
	target, err := mp.parseDecodeTarget(e)
	if err != nil {
		return sourceElement{}, fmt.Errorf("<%s> for: %w", e.Name, err)
	}
	for _, a := range e.Attributes {
		switch a := a.(type) {
		case *parser.ConstantAttribute:
			mp.append(" " + a.Key.String() + `="` + a.Value + `"`)
			if key, ok := strings.CutPrefix(a.Key.String(), "phx-value-"); ok {
				if err := values.add(e.Name, key, phxLiteral(a.Value)); err != nil {
					return sourceElement{}, err
				}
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
				if err := values.add(e.Name, strings.TrimPrefix(key, "phx-value-"), phxExpression(f)); err != nil {
					return sourceElement{}, err
				}
			case strings.HasPrefix(key, "phx-"):
				event := strings.TrimPrefix(key, "phx-")
				ref, err := mp.handlerRef(e.Name, event, a.Expression.Value, target)
				if err != nil {
					return sourceElement{}, fmt.Errorf("<%s> %s: %w", e.Name, key, err)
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
		case *parser.ConditionalAttribute:
			branches, err := mp.consumeCondAttr(e, a, target)
			if err != nil {
				return sourceElement{}, err
			}
			conds = append(conds, branches)
		default:
			return sourceElement{}, fmt.Errorf("<%s>: %T is not supported yet", e.Name, a)
		}
	}
	if scripts >= 0 {
		mp.slots[scripts] = newScriptsSlot(mp.lv, calls[0].excerpt, calls)
	}
	var inputs []groupInput
	if e.Name == "form" {
		inputs = groupInputs(e.Children)
	}
	return newSourceElement(e.Name, values, refs, conds, inputs)
}

// groupInput records a form checkbox or radio with a literal name and any literal value.
type groupInput struct {
	typ, name, value string // value is empty when an expression computes it
}

// groupInputs collects checkboxes and radios with literal names from the nodes.
func groupInputs(nodes []parser.Node) []groupInput {
	var inputs []groupInput
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.Element:
			typ, name := literalAttr(n, "type"), literalAttr(n, "name")
			if n.Name == "input" && (typ == "checkbox" || typ == "radio") && name != "" {
				inputs = append(inputs, groupInput{typ: typ, name: name, value: literalAttr(n, "value")})
			}
			inputs = append(inputs, groupInputs(n.Children)...)
		case *parser.ForExpression:
			inputs = append(inputs, groupInputs(n.Children)...)
		case *parser.IfExpression:
			inputs = append(inputs, groupInputs(n.Then)...)
			for _, b := range n.ElseIfs {
				inputs = append(inputs, groupInputs(b.Then)...)
			}
			inputs = append(inputs, groupInputs(n.Else)...)
		case *parser.SwitchExpression:
			for _, c := range n.Cases {
				inputs = append(inputs, groupInputs(c.Children)...)
			}
		}
	}
	return inputs
}

// literalAttr returns a literal attribute value, or an empty string when none is present.
func literalAttr(e *parser.Element, key string) string {
	for _, a := range e.Attributes {
		if c, ok := a.(*parser.ConstantAttribute); ok && c.Key.String() == key {
			return c.Value
		}
	}
	return ""
}

// openAttrSlot writes an attribute whose value is a slot, inside its quotes.
//
//	<p title={ s }>x</p>
//	   ^^^^^ ^^^^^
//	   key   the slot
//	"<p title=\"", "\">x</p>"   the statics it leaves on each side of the slot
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
//
//	onclick={ greet(g.Name) }
//	^^
//	hx-on:click={ s }
//	^^^^^^
//	title={ s }      not a script: templ writes the value as text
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
	nodes := withoutEdgeWhitespace(n.Children)
	key := transform.KeyVar(n)
	stream := mp.stream
	mp.stream = ""
	row := newMarkupParser(mp.lv, mp.state, mp.outside)
	row.locals = slices.Clone(mp.locals)
	row.loops = append(slices.Clone(mp.loops), newLoopScope(newExcerpt(header, n.Expression.Range.From), f, key, stream))
	row.row = true
	if el, ok := singleElement(nodes); ok {
		err = row.parseRoot(nodes, el, next)
	} else {
		err = row.parseBody(nodes, next)
	}
	if err != nil {
		return err
	}
	if !slices.Contains(row.locals, key) {
		return fmt.Errorf("%s: for %s: internal error: the row declares no %s, so the keys transform did not run", lineCol(n.Expression.Range.From), header, key)
	}
	statics, slots, sources, codes := row.done()
	mp.sources = append(mp.sources, sources...)
	mp.openSlot(newLoopSlot(newExcerpt(header, n.Expression.Range.From), f, key, stream, mp.lv, statics, slots, codes))
	return nil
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
			if err := mp.consumeCode(n); err != nil {
				return err
			}
		case *parser.Element:
			inner := newMarkupParser(mp.lv, mp.state, mp.outside)
			inner.locals = mp.locals
			inner.loops = mp.loops
			inner.row = true
			if err := inner.parse([]parser.Node{n}, nil); err != nil {
				return err
			}
			statics, slots, sources, codes := inner.done()
			mp.sources = append(mp.sources, sources...)
			mp.openSlot(newRootSlot(statics, slots, codes))
			mp.consumeTrailingSpace(el, next)
		}
	}
	return nil
}

// withoutEdgeWhitespace drops the whitespace nodes at a loop body's ends, as templ does.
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

// consumeIf parses each branch separately and opens a cond slot.
// It supplies an empty else branch when the if has none.
func (mp *markupParser) consumeIf(n *parser.IfExpression, next parser.Node) error {
	conds := []parser.Expression{n.Expression}
	thens := [][]parser.Node{n.Then}
	for _, e := range n.ElseIfs {
		conds = append(conds, e.Expression)
		thens = append(thens, e.Then)
	}
	locals := slices.Clone(mp.locals)
	branches := make([]condBranch, 0, len(conds))
	for k, cond := range conds {
		f, err := gosrc.ParseIf(cond.Value)
		if err != nil {
			return err
		}
		for _, v := range f.Vars {
			if v == mp.state || v == mp.lv {
				return fmt.Errorf("if %s: the name %s shadows the template's parameter", cond.Value, v)
			}
		}
		locals = append(locals, f.Vars...)
		b, err := mp.parseBranch(excerptOf(cond), thens[k], locals, next)
		if err != nil {
			return err
		}
		branches = append(branches, b)
	}
	orElse, err := mp.parseBranch(excerpt{}, n.Else, locals, next)
	if err != nil {
		return err
	}
	mp.openSlot(newCondSlot(branches, orElse))
	return nil
}

// parseBranch parses the branch with its own parser and the names in scope.
// It adds the branch's source elements to the template so that handlers
// inside the branch use the usual binding rules.
func (mp *markupParser) parseBranch(cond excerpt, nodes []parser.Node, locals []string, next parser.Node) (condBranch, error) {
	branch := mp.branchParser(slices.Clone(locals))
	if err := branch.parseBody(withoutEdgeWhitespace(nodes), next); err != nil {
		return condBranch{}, err
	}
	statics, slots, sources, codes := branch.done()
	mp.sources = append(mp.sources, sources...)
	return newCondBranch(cond, statics, slots, codes), nil
}

// branchParser creates a branch's parser, with locals in scope.
func (mp *markupParser) branchParser(locals []string) markupParser {
	return markupParser{lv: mp.lv, state: mp.state, outside: mp.outside, locals: locals, loops: mp.loops, row: mp.row, branch: true}
}

// consumeSwitch opens a cond slot with a branch for each case.
func (mp *markupParser) consumeSwitch(n *parser.SwitchExpression, next parser.Node) error {
	sw, err := gosrc.ParseSwitch(n.Expression.Value)
	if err != nil {
		return err
	}
	for _, v := range sw.Vars {
		if v == mp.state || v == mp.lv {
			return fmt.Errorf("switch %s: the name %s shadows the template's parameter", n.Expression.Value, v)
		}
	}
	locals := append(slices.Clone(mp.locals), sw.Vars...)
	orElse, err := mp.parseBranch(excerpt{}, nil, locals, next)
	if err != nil {
		return err
	}
	var cases []condBranch
	for _, c := range n.Cases {
		if strings.HasPrefix(c.Expression.Value, "default") {
			if orElse, err = mp.parseBranch(excerpt{}, c.Children, locals, next); err != nil {
				return err
			}
			continue
		}
		b, err := mp.parseBranch(caseList(c.Expression), c.Children, locals, next)
		if err != nil {
			return err
		}
		cases = append(cases, b)
	}
	mp.openSlot(newSwitchSlot(excerptOf(n.Expression), cases, orElse))
	return nil
}

// caseList extracts a case's expressions and their source position, excluding the keyword and colon.
//
//	case "a":
//	     ^^^  the excerpt, at the column after "case "
//	case t.Missing:
//	     ^^^^^^^^^
func caseList(clause parser.Expression) excerpt {
	list := strings.TrimLeft(strings.TrimPrefix(clause.Value, "case"), " \t")
	at := clause.Range.From
	at.Index += int64(len(clause.Value) - len(list))
	at.Col += uint32(len(clause.Value) - len(list))
	return newExcerpt(strings.TrimRight(strings.TrimSuffix(strings.TrimRight(list, " \t"), ":"), " \t"), at)
}

// consumeCondAttr opens a cond slot for an if among the attributes, returning its bindings.
func (mp *markupParser) consumeCondAttr(e *parser.Element, a *parser.ConditionalAttribute, target *decodeTarget) ([2]sourceElement, error) {
	f, err := gosrc.ParseIf(a.Expression.Value)
	if err != nil {
		return [2]sourceElement{}, err
	}
	for _, v := range f.Vars {
		if v == mp.state || v == mp.lv {
			return [2]sourceElement{}, fmt.Errorf("<%s> if %s: the name %s shadows the template's parameter", e.Name, a.Expression.Value, v)
		}
	}
	locals := append(slices.Clone(mp.locals), f.Vars...)
	then, thenBindings, err := mp.attrBranch(e, excerptOf(a.Expression), a.Then, locals, target)
	if err != nil {
		return [2]sourceElement{}, err
	}
	orElse, elseBindings, err := mp.attrBranch(e, excerpt{}, a.Else, locals, target)
	if err != nil {
		return [2]sourceElement{}, err
	}
	mp.openSlot(newCondSlot([]condBranch{then}, orElse))
	return [2]sourceElement{thenBindings, elseBindings}, nil
}

// attrBranch parses a branch's attributes with its own parser, returning its bindings too.
func (mp *markupParser) attrBranch(e *parser.Element, cond excerpt, attrs []parser.Attribute, locals []string, target *decodeTarget) (condBranch, sourceElement, error) {
	branch := mp.branchParser(locals)
	bindings, err := branch.consumeBranchAttrs(e, attrs, target)
	if err != nil {
		return condBranch{}, sourceElement{}, err
	}
	statics, slots, _, codes := branch.done()
	return newCondBranch(cond, statics, slots, codes), bindings, nil
}

// consumeBranchAttrs writes the attributes of a conditional attribute's branch.
// It returns their bindings.
func (mp *markupParser) consumeBranchAttrs(e *parser.Element, attrs []parser.Attribute, target *decodeTarget) (sourceElement, error) {
	values := phxValues{}
	var refs []handlerRef
	var conds [][2]sourceElement
	for _, a := range attrs {
		switch a := a.(type) {
		case *parser.ConstantAttribute:
			key := a.Key.String()
			if key == "key" || key == "phx-update" {
				return sourceElement{}, fmt.Errorf("<%s> %s inside a conditional attribute is not supported yet", e.Name, key)
			}
			mp.append(" " + key + `="` + a.Value + `"`)
			if name, ok := strings.CutPrefix(key, "phx-value-"); ok {
				if err := values.add(e.Name, name, phxLiteral(a.Value)); err != nil {
					return sourceElement{}, err
				}
			}
		case *parser.BoolConstantAttribute:
			mp.append(" " + a.Key.String())
		case *parser.BoolExpressionAttribute:
			mp.openSlot(newBoolAttrSlot(excerptOf(a.Expression), a.Key.String()))
		case *parser.ExpressionAttribute:
			key := a.Key.String()
			f := excerptOf(a.Expression)
			switch {
			case key == "key" || key == "phx-update":
				return sourceElement{}, fmt.Errorf("<%s> %s inside a conditional attribute is not supported yet", e.Name, key)
			case strings.HasPrefix(key, "phx-value-"):
				mp.openAttrSlot(key, newTextSlot(f))
				if err := values.add(e.Name, strings.TrimPrefix(key, "phx-value-"), phxExpression(f)); err != nil {
					return sourceElement{}, err
				}
			case strings.HasPrefix(key, "phx-"):
				event := strings.TrimPrefix(key, "phx-")
				ref, err := mp.handlerRef(e.Name, event, a.Expression.Value, target)
				if err != nil {
					return sourceElement{}, fmt.Errorf("<%s> %s: %w", e.Name, key, err)
				}
				refs = append(refs, ref)
				mp.openAttrSlot(key, newTextSlot(f))
			case isScriptAttribute(key):
				return sourceElement{}, fmt.Errorf("<%s> %s inside a conditional attribute is not supported yet, since templ writes its script before the element whatever the condition", e.Name, key)
			case key == "class":
				return sourceElement{}, fmt.Errorf("<%s> class={ %s } inside a conditional attribute is not supported yet, so write class={ templ.KV(...) } on the element", e.Name, a.Expression.Value)
			case key == "style":
				mp.openAttrSlot(key, newStyleAttrSlot(f))
			case isURLAttribute(e.Name, key):
				mp.openAttrSlot(key, newURLSlot(f))
			default:
				mp.openAttrSlot(key, newTextSlot(f))
			}
		case *parser.ConditionalAttribute:
			branches, err := mp.consumeCondAttr(e, a, target)
			if err != nil {
				return sourceElement{}, err
			}
			conds = append(conds, branches)
		default:
			return sourceElement{}, fmt.Errorf("<%s>: %T is not supported yet", e.Name, a)
		}
	}
	return newSourceElement(e.Name, values, refs, conds, nil)
}
