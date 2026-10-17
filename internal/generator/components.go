// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"
	"go/token"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

// parseComponentCallArgs splits a component call's arguments: lv,
// the state, then the rest, false without the first two.
//
//	cellPanel(lv.WithField("Left"), &b.Left, opts)
//	          ^^^^^^^^^^^^^^^^^^^^  ^^^^^^^  ^^^^
//	          lv                    state    rest
func parseComponentCallArgs(call gosrc.Call) (lv, state string, rest []string, ok bool) {
	if len(call.Args) < 2 {
		return "", "", nil, false
	}
	return call.Args[0], call.Args[1], call.Args[2:], true
}

// consumeComponentCall opens a slot for a call of another template.
//
//	<div>@cellPanel(lv.WithField("Left"), &b.Left)</div>
//	     ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^  the slot, between the statics
//	                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^   its excerpt: cellPanelTree(lv.WithField("Left"), &b.Left)
//	<li>@badge(it.ID)</li>
//	     ^^^^^^^^^^^^  a plain call's excerpt: livegen.Markup(lv, badge(it.ID))
func (mp *markupParser) consumeComponentCall(n *parser.TemplElementExpression) error {
	expr := n.Expression.Value
	call, err := gosrc.ParseCall(expr)
	if err != nil || !isTemplateName(call.Fun) {
		return fmt.Errorf("@%s: want a call of a template, maybe of another package", expr)
	}
	if !mp.isLiveCall(call) {
		if len(n.Children) > 0 {
			return fmt.Errorf("@%s: children are not supported yet for a plain call", expr)
		}
		mp.openSlot(newPlainSlot(mp.lv, newExcerpt(expr, n.Expression.Range.From)))
		return nil
	}
	if handler, ok := childHandler(n.Children); ok {
		return fmt.Errorf("@%s: %s inside the children of @%s: the tree never renders a live call's children, so the handler gets no entry", expr, handler, call.Fun)
	}
	if mp.row && mp.rowCall(call) {
		return mp.consumeRowCall(n, call, expr)
	}
	lvArg, state, _, ok := parseComponentCallArgs(call)
	if !ok {
		return fmt.Errorf("@%s: want %s, alone or with With calls, and the state as arguments", expr, mp.lv)
	}
	id, key, err := componentID(lvArg, mp.lv)
	if err != nil {
		return fmt.Errorf("@%s: %w", expr, err)
	}
	open := strings.IndexByte(expr, '(')
	at := n.Expression.Range.From
	at.Col += uint32(open + 1)
	argText := expr[open+1 : strings.LastIndexByte(expr, ')')]
	mp.openSlot(newComponentSlot(call.Fun, id, key, state, len(n.Children) > 0, newExcerpt(argText, at)))
	return nil
}

// consumeRowCall opens a row call's slot under the row's path the sugar wrote.
//
//	<li key={ it.ID }>@rowCounter(lv.WithField("Items").WithKey(_key13_7).WithField("Counter"), &it.Counter)</li>
//	                              ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^  the excerpt
//	                              ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^  the row's path: field Items, key _key13_7
//	                                                                     ^^^^^^^^^^^^^^^^^^^^^  the element's field
func (mp *markupParser) consumeRowCall(n *parser.TemplElementExpression, call gosrc.Call, expr string) error {
	lvArg, state, _, ok := parseComponentCallArgs(call)
	if !ok {
		return fmt.Errorf("@%s: want %s and the state as arguments", expr, mp.lv)
	}
	if slices.ContainsFunc(mp.loops, func(l loopScope) bool { return l.stream != "" }) {
		return fmt.Errorf("%s: @%s: a stream row cannot hold a live component, since the server keeps no state for a row, so bind a handler of the template's state with the row's key", lineCol(n.Expression.Range.From), call.Fun)
	}
	if lvArg == mp.lv {
		return fmt.Errorf("%s: @%s: internal error: the call in a row has no row id, so the sugar transform did not run", lineCol(n.Expression.Range.From), expr)
	}
	keys, ok := rowKeysOf(lvArg, mp.lv)
	if vars := mp.keyVars(); !ok || len(keys) == 0 || keys[len(keys)-1] != vars[len(vars)-1] || !inOrder(keys, vars) {
		return fmt.Errorf("%s: @%s: a component call in a row gets its id from the row's key, so write %s alone", lineCol(n.Expression.Range.From), expr, mp.lv)
	}
	if l := mp.loops[len(mp.loops)-1]; !l.keyRead {
		return fmt.Errorf("@%s: for %s: a component call in a row must follow the element with the key", expr, l.header.text)
	}
	open := strings.IndexByte(expr, '(')
	at := n.Expression.Range.From
	at.Col += uint32(open + 1)
	argText := expr[open+1 : strings.LastIndexByte(expr, ')')]
	mp.openSlot(newRowComponentSlot(call.Fun, lvArg, slices.Clone(mp.loops), state, len(n.Children) > 0, newExcerpt(argText, at)))
	return nil
}

// rowCall reports whether a call in a row takes the row's checks.
// A call on a state path, or with lv alone, takes the ordinary ones.
func (mp *markupParser) rowCall(call gosrc.Call) bool {
	if slices.ContainsFunc(mp.loops, func(l loopScope) bool { return l.stream != "" }) || len(call.Args) == 0 {
		return true
	}
	keys, ok := rowKeysOf(call.Args[0], mp.lv)
	return !ok || len(keys) > 0
}

// rowKeysOf reads the key variables out of a row's chain of With calls.
//
//	lv.WithField("Rows").WithKey(_key14_8).WithField("Cells").WithKey(_key16_10)
//	                             ^^^^^^^^                             ^^^^^^^^^
//	                             the key variables, in the order of their loops
func rowKeysOf(expr, lv string) ([]string, bool) {
	var keys []string
	for expr != lv {
		call, err := gosrc.ParseCall(expr)
		dot := strings.LastIndexByte(call.Fun, '.')
		if err != nil || len(call.Args) != 1 || dot < 0 {
			return nil, false
		}
		switch call.Fun[dot+1:] {
		case "WithKey":
			keys = append(keys, call.Args[0])
		case "WithField", "WithCall":
		default:
			return nil, false
		}
		expr = call.Fun[:dot]
	}
	slices.Reverse(keys)
	return keys, true
}

// inOrder reports whether every key is one of the vars, in their order.
func inOrder(keys, vars []string) bool {
	i := 0
	for _, v := range vars {
		if i < len(keys) && keys[i] == v {
			i++
		}
	}
	return i == len(keys)
}

// keyVars lists the key variables of the loops around the parsed nodes.
func (mp *markupParser) keyVars() []string {
	keys := make([]string, len(mp.loops))
	for i, l := range mp.loops {
		keys[i] = l.key
	}
	return keys
}

// isLoopVar reports whether a name is a variable of an enclosing loop.
func (mp *markupParser) isLoopVar(name string) bool {
	for _, l := range mp.loops {
		if slices.Contains(l.vars, name) {
			return true
		}
	}
	return false
}

// handlerRef parses a handler attribute and resolves a recorded receiver's type path.
//
//	livegen.On(lv, "Reverse", r.Reverse)                                         the state's method, no type path
//	                          ^^^^^^^^^
//	livegen.On(_lv_1.Target(&r.Stats), "Hit", r.Stats.Hit)                       recorded, type path Stats
//	                                          ^^^^^^^^^^^
//	livegen.On(_lv_2.Target(it.Owner), "Promote", it.Owner.Promote)              recorded, type path Items [] Owner
//	                                              ^^^^^^^^^^^^^^^^
func (mp *markupParser) handlerRef(event string, attr *parser.ExpressionAttribute, target *decodeTarget) (handlerRef, error) {
	expr := attr.Expression.Value
	ref, err := handlerRefOf(event, attr, mp.lv, target)
	if err != nil || !ref.recorded {
		return ref, err
	}
	var path []string
	if ref.field != "" {
		path = strings.Split(ref.field, ".")
	}
	if ref.receiver == mp.state {
		return ref.typed(path), nil
	}
	elem, err := mp.elementTypePath(ref.receiver)
	if err != nil {
		return handlerRef{}, fmt.Errorf("%s: %w", expr, err)
	}
	return ref.typed(append(elem, path...)), nil
}

// elementTypePath gives a loop element's type path from the state.
//
//	for _, row := range g.Rows {        row: Rows []
//	  for _, c := range row.Cells {     c: Rows [] Cells []
func (mp *markupParser) elementTypePath(name string) ([]string, error) {
	i := slices.IndexFunc(mp.loops, func(l loopScope) bool { return l.value == name })
	if i < 0 {
		return nil, fmt.Errorf("want a method of the state, of a field, or of a loop's element, not of %s", name)
	}
	sel, err := gosrc.ParseSelector(mp.loops[i].rangeOf)
	if err != nil || sel.Ptr {
		return nil, fmt.Errorf("for %s: a handler on the element needs a range over a field", mp.loops[i].header.text)
	}
	fields := append(slices.Clone(sel.Path[1:]), sel.Sel, "[]")
	if sel.Path[0] == mp.state {
		return fields, nil
	}
	outer, err := mp.elementTypePath(sel.Path[0])
	if err != nil {
		return nil, err
	}
	return append(outer, fields...), nil
}

// isLiveCall reports whether a call passes the template's lv first, alone or with With calls.
//
//	cellPanel(lv, &b.Left)                  live
//	          ^^
//	cellPanel(lv.WithID("Left"), &b.Left)   live
//	          ^^^^^^^^^^^^^^^^^
//	badge(it.ID)                            plain
func (mp *markupParser) isLiveCall(call gosrc.Call) bool {
	if len(call.Args) == 0 {
		return false
	}
	first := call.Args[0]
	if first == mp.lv {
		return true
	}
	for _, with := range []string{".WithID(", ".WithField(", ".WithCall(", ".WithKey("} {
		if strings.HasPrefix(first, mp.lv+with) {
			return true
		}
	}
	return false
}

// isTemplateName reports whether a callee names a template, as name or pkg.Name.
func isTemplateName(fun string) bool {
	pkg, name, qualified := strings.Cut(fun, ".")
	if !qualified {
		return token.IsIdentifier(fun)
	}
	return token.IsIdentifier(pkg) && token.IsIdentifier(name)
}

// componentID reads an id from lv's path calls or from a literal lv.WithID, or a key expression.
//
//	lv.WithField("LP").WithField("Inner")   id LP.Inner, no key
//	lv.WithCall("Cell")                     id Cell()
//	lv.WithField("Left").WithID("L")        id Left#L
//	lv.WithField("Left").WithID(b.Key)      no id, and the argument's text as the key
//	lv                                      the empty id, for a call on the caller's state
func componentID(arg, lv string) (bennu.ComponentID, string, error) {
	if path, ok := pathCtx(arg, lv); ok {
		return path.ID(), "", nil // the empty id for lv alone
	}
	call, err := gosrc.ParseCall(arg)
	unwritten := fmt.Errorf("want %s, alone or with WithField and WithCall calls, and at most one WithID after them, as the first argument", lv)
	if err != nil || !strings.HasSuffix(call.Fun, ".WithID") || len(call.Args) != 1 {
		return bennu.ComponentID{}, "", unwritten
	}
	path, ok := pathCtx(strings.TrimSuffix(call.Fun, ".WithID"), lv)
	if !ok {
		return bennu.ComponentID{}, "", unwritten
	}
	id, err := gosrc.ParseStringLiteral(call.Args[0])
	if err != nil {
		return bennu.ComponentID{}, arg, nil // an id from an expression, named by its Go text
	}
	return path.WithID(id).ID(), "", nil
}

// pathCtx returns the Ctx that a chain of WithField and WithCall calls on lv builds from the page's.
func pathCtx(arg, lv string) (bennu.Ctx, bool) {
	var calls []gosrc.Call
	for arg != lv {
		call, err := gosrc.ParseCall(arg)
		dot := strings.LastIndexByte(call.Fun, '.')
		if err != nil || len(call.Args) != 1 || dot < 0 {
			return bennu.Ctx{}, false
		}
		calls = append(calls, call)
		arg = call.Fun[:dot]
	}
	path := bennu.Ctx{}
	for _, call := range slices.Backward(calls) {
		name, err := gosrc.ParseStringLiteral(call.Args[0])
		if err != nil {
			return bennu.Ctx{}, false
		}
		switch call.Fun[strings.LastIndexByte(call.Fun, '.')+1:] {
		case "WithField":
			path = path.WithField(name)
		case "WithCall":
			path = path.WithCall(name)
		default:
			return bennu.Ctx{}, false
		}
	}
	return path, true
}

// childHandler names a handler attribute among the children, as <button> phx-click.
func childHandler(nodes []parser.Node) (string, bool) {
	found := ""
	templsrc.Elements(nodes, true, func(e *parser.Element) {
		if key, ok := handlerKey(e.Attributes); ok && found == "" {
			found = "<" + e.Name + "> " + key
		}
	})
	return found, found != ""
}

// handlerKey returns the key of a handler attribute in the list or its branches.
func handlerKey(attrs []parser.Attribute) (string, bool) {
	for _, a := range attrs {
		switch a := a.(type) {
		case *parser.ExpressionAttribute:
			key := a.Key.String()
			if strings.HasPrefix(key, "phx-") && !strings.HasPrefix(key, "phx-value-") {
				return key, true
			}
		case *parser.ConditionalAttribute:
			if key, ok := handlerKey(a.Then); ok {
				return key, true
			}
			if key, ok := handlerKey(a.Else); ok {
				return key, true
			}
		}
	}
	return "", false
}
