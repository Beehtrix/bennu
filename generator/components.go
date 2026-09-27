// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"
	"go/token"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/gosrc"
)

// parseComponentCallArgs splits a component call's arguments: lv,
// the state, then the rest, false without the first two.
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
		return fmt.Errorf("@%s: a component call in a loop is not supported yet", expr)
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

// isLiveCall reports whether a call passes the template's lv first, alone or with WithID.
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
