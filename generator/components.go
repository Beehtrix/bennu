// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"
	"go/token"
	"strconv"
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
	lvArg, state, _, ok := parseComponentCallArgs(call)
	if !ok {
		return fmt.Errorf("@%s: want %s, alone or with WithID, and the state as arguments", expr, mp.lv)
	}
	for _, name := range mp.outside {
		used, err := gosrc.UsesIdent(state, name)
		if err != nil {
			return fmt.Errorf("@%s: %w", expr, err)
		}
		if used {
			return fmt.Errorf("@%s: the state argument uses the parameter %s, but the dispatch methods see only the state", expr, name)
		}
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
	first := strings.TrimSpace(call.Args[0])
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
	if strings.TrimSpace(arg) == lv {
		return component.NoID(), "", nil
	}
	call, err := gosrc.ParseCall(arg)
	if err != nil || call.Fun != lv+".WithID" || len(call.Args) != 1 {
		return component.ID{}, "", fmt.Errorf("want %s, alone or with WithID, as the first argument", lv)
	}
	id, err := strconv.Unquote(call.Args[0])
	if err != nil {
		return component.NoID(), strings.TrimSpace(call.Args[0]), nil
	}
	parsed, err := component.NewID(id)
	return parsed, "", err
}
