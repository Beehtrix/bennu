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
	if len(n.Children) > 0 {
		return fmt.Errorf("@%s: children are not supported yet", expr)
	}
	call, err := gosrc.ParseCall(expr)
	if err != nil || !token.IsIdentifier(call.Fun) {
		return fmt.Errorf("@%s: want a call of a template in this package", expr)
	}
	lvArg, state, _, ok := parseComponentCallArgs(call)
	if !ok {
		return fmt.Errorf("@%s: want %s, alone or with WithID, and the state as arguments", expr, mp.lv)
	}
	id, err := componentID(lvArg, mp.lv)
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
	mp.openSlot(newComponentSlot(call.Fun, id, state, newExcerpt(argText, at)))
	return nil
}

// componentID reads the literal id out of lv.WithID("id"), or no id.
func componentID(arg, lv string) (component.ID, error) {
	if strings.TrimSpace(arg) == lv {
		return component.NoID(), nil
	}
	call, err := gosrc.ParseCall(arg)
	if err != nil || call.Fun != lv+".WithID" || len(call.Args) != 1 {
		return component.ID{}, fmt.Errorf("want %s, alone or with WithID, as the first argument", lv)
	}
	id, err := strconv.Unquote(call.Args[0])
	if err != nil {
		return component.ID{}, fmt.Errorf("want a literal id, got %s", call.Args[0])
	}
	return component.NewID(id)
}
