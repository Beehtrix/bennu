// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"
	"go/token"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/gosrc"
	"github.com/bilus/live-templ/templsrc"
)

// parseComponentCallArgs splits a component call's arguments: lv,
// the state, then the rest, false without the first two.
//
//	cellPanel(lv.WithID("Left"), &b.Left, opts)
//	          ^^^^^^^^^^^^^^^^^  ^^^^^^^  ^^^^
//	          lv                 state    rest
func parseComponentCallArgs(call gosrc.Call) (lv, state string, rest []string, ok bool) {
	if len(call.Args) < 2 {
		return "", "", nil, false
	}
	return call.Args[0], call.Args[1], call.Args[2:], true
}

// rejectNames fails when the state argument uses one of the names, which what describes.
func rejectNames(state string, names []string, what string) error {
	for _, name := range names {
		used, err := gosrc.UsesIdent(state, name)
		if err != nil {
			return err
		}
		if used {
			return fmt.Errorf("the state argument uses %s, but the dispatch methods see only the state", fmt.Sprintf(what, name))
		}
	}
	return nil
}

// consumeComponentCall opens a slot for a call of another template.
//
//	<div>@cellPanel(lv.WithID("Left"), &b.Left)</div>
//	     ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^  the slot, between the statics
//	                ^^^^^^^^^^^^^^^^^^^^^^^^^^   its excerpt: cellPanelTree(lv.WithID("Left"), &b.Left)
//	<li>@badge(it.ID)</li>
//	     ^^^^^^^^^^^^  a plain call's excerpt: live.Markup(lv, badge(it.ID))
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
	if mp.row {
		return mp.consumeRowCall(n, call, expr)
	}
	lvArg, state, _, ok := parseComponentCallArgs(call)
	if !ok {
		return fmt.Errorf("@%s: want %s, alone or with WithID, and the state as arguments", expr, mp.lv)
	}
	if err := rejectNames(state, mp.outside, "the parameter %s"); err != nil {
		return fmt.Errorf("@%s: %w", expr, err)
	}
	if err := rejectNames(state, mp.locals, "%s from a Go code block"); err != nil {
		return fmt.Errorf("@%s: %w", expr, err)
	}
	if p, err := gosrc.ParsePrimary(state); mp.state != "" && (err != nil || p.Name != mp.state) {
		return fmt.Errorf("@%s: the state argument must start at the state parameter %s", expr, mp.state)
	}
	id, key, err := componentID(lvArg, mp.lv)
	if err != nil {
		return fmt.Errorf("@%s: %w", expr, err)
	}
	for _, prev := range componentSlots(mp.slots) {
		if !id.IsEmpty() && prev.id.String() == id.String() {
			return fmt.Errorf("@%s: the id %q is used twice", expr, id)
		}
	}
	open := strings.IndexByte(expr, '(')
	at := n.Expression.Range.From
	at.Col += uint32(open + 1)
	argText := expr[open+1 : strings.LastIndexByte(expr, ')')]
	mp.openSlot(newComponentSlot(call.Fun, id, key, state, len(n.Children) > 0, newExcerpt(argText, at)))
	return nil
}

// consumeRowCall opens a row call's slot under the row id the sugar wrote.
//
//	<li key={ it.ID }>@rowCounter(lv.WithID(live.RowID("Items", _key13_7)).WithID("Counter"), &it.Counter)</li>
//	                              ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^  the excerpt
//	                                        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^  the row id: name Items, keys _key13_7
//	                                                                          ^^^^^^^^^^^^^^^^^^  stripped by withoutFieldIDs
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
	_, written, err := componentID(withoutFieldIDs(lvArg), mp.lv)
	if err != nil {
		return fmt.Errorf("@%s: %w", expr, err)
	}
	name, keys, ok := rowIDOf(written)
	if !ok || !slices.Equal(keys, mp.keyVars()) {
		return fmt.Errorf("%s: @%s: a component call in a row gets its id from the row's key, so write %s alone", lineCol(n.Expression.Range.From), expr, mp.lv)
	}
	if err := mp.checkRowCall(state); err != nil {
		return fmt.Errorf("@%s: %w", expr, err)
	}
	open := strings.IndexByte(expr, '(')
	at := n.Expression.Range.From
	at.Col += uint32(open + 1)
	argText := expr[open+1 : strings.LastIndexByte(expr, ')')]
	mp.openSlot(newRowComponentSlot(call.Fun, name, slices.Clone(mp.loops), state, len(n.Children) > 0, newExcerpt(argText, at)))
	return nil
}

// rowIDOf reads the name and the key variables out of a live.RowID call.
//
//	live.RowID("Rows", _key14_8, _key16_10)
//	           ^^^^^^  ^^^^^^^^^^^^^^^^^^^
//	           name    keys, one per loop around the call
func rowIDOf(expr string) (string, []string, bool) {
	call, err := gosrc.ParseCall(expr)
	if err != nil || call.Fun != templsrc.LivePkgName+".RowID" || len(call.Args) < 2 {
		return "", nil, false
	}
	name, err := gosrc.ParseStringLiteral(call.Args[0])
	if err != nil {
		return "", nil, false
	}
	return name, call.Args[1:], true
}

// keyVars lists the key variables of the loops around the parsed nodes.
func (mp *markupParser) keyVars() []string {
	keys := make([]string, len(mp.loops))
	for i, l := range mp.loops {
		keys[i] = l.key
	}
	return keys
}

// withoutFieldIDs removes the field WithID calls after a row id.
//
//	lv.WithID(live.RowID("Items", _key13_7)).WithID("Counter")
//	^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^  what remains
//	                                        ^^^^^^^^^^^^^^^^^^  stripped, with any literal WithID after it
func withoutFieldIDs(arg string) string {
	for {
		call, err := gosrc.ParseCall(arg)
		if err != nil || !strings.HasSuffix(call.Fun, ".WithID") || len(call.Args) != 1 {
			return arg
		}
		if _, err := gosrc.ParseStringLiteral(call.Args[0]); err != nil {
			return arg
		}
		arg = strings.TrimSuffix(call.Fun, ".WithID")
	}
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
//	live.On(lv, r.Reverse)                                        the state's method, no type path
//	            ^^^^^^^^^
//	live.On(_lv_Stats.Target(&r.Stats), r.Stats.Hit)              recorded, type path Stats
//	                                    ^^^^^^^^^^^
//	live.On(_lv_Items_Owner.Target(it.Owner), it.Owner.Promote)   recorded, type path Items [] Owner
//	                                          ^^^^^^^^^^^^^^^^
func (mp *markupParser) handlerRef(element, event, expr string, target *decodeTarget) (handlerRef, error) {
	ref, err := handlerRefOf(element, event, expr, mp.lv, target)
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

// checkRowCall rejects a row call the dispatch walk could not replay.
func (mp *markupParser) checkRowCall(state string) error {
	if err := rejectNames(state, mp.outside, "the parameter %s"); err != nil {
		return err
	}
	if err := rejectNames(state, mp.locals, "%s from a Go code block"); err != nil {
		return err
	}
	if p, err := gosrc.ParsePrimary(state); err != nil || (p.Name != mp.state && !mp.isLoopVar(p.Name)) {
		return fmt.Errorf("the state argument must start at the state parameter %s or at a loop variable", mp.state)
	}
	var seen []string
	for _, l := range mp.loops {
		if p, err := gosrc.ParsePrimary(l.rangeOf); err != nil || (p.Name != mp.state && !slices.Contains(seen, p.Name)) {
			return fmt.Errorf("for %s: the range does not start at the state parameter %s, so an event could not find the row again", l.header.text, mp.state)
		}
		if l.keyExpr == "" {
			return fmt.Errorf("for %s: a component call in a row must follow the element with the key", l.header.text)
		}
		for _, name := range slices.Concat(mp.outside, mp.locals) {
			used, err := gosrc.UsesIdent(l.keyExpr, name)
			if err != nil {
				return err
			}
			if used {
				return fmt.Errorf("for %s: the key uses %s, which the dispatch walk cannot see, so write the key from the loop variables and the state", l.header.text, name)
			}
		}
		seen = append(seen, l.vars...)
	}
	return nil
}

// isLiveCall reports whether a call passes the template's lv first, alone or with WithID.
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
	return first == mp.lv || strings.HasPrefix(first, mp.lv+".WithID(")
}

// isTemplateName reports whether a callee names a template, as name or pkg.Name.
func isTemplateName(fun string) bool {
	pkg, name, qualified := strings.Cut(fun, ".")
	if !qualified {
		return token.IsIdentifier(fun)
	}
	return token.IsIdentifier(pkg) && token.IsIdentifier(name)
}

// componentID reads a literal id or a key expression from lv.WithID.
//
//	lv.WithID("Left")    id Left, no key
//	          ^^^^^^
//	lv.WithID(b.Key)     no id, the key expression b.Key
//	          ^^^^^
//	lv                   the empty id, for a call without WithID
func componentID(arg, lv string) (component.ID, string, error) {
	if arg == lv {
		return component.NoID(), "", nil
	}
	call, err := gosrc.ParseCall(arg)
	if err != nil || call.Fun != lv+".WithID" || len(call.Args) != 1 {
		return component.ID{}, "", fmt.Errorf("want %s, alone or with WithID, as the first argument", lv)
	}
	written := call.Args[0]
	id, err := gosrc.ParseStringLiteral(written)
	isStringLiteral := err == nil
	if !isStringLiteral {
		return component.NoID(), written, nil
	}
	parsed, err := component.NewID(id)
	return parsed, "", err
}
