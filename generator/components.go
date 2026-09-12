// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"
	"go/token"
	"strconv"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/live-templ/gosrc"
)

// parseComponentCallArgs splits a component call's arguments: the ctx,
// the state, then the rest, false without the first two.
func parseComponentCallArgs(call gosrc.Call) (ctx, state string, rest []string, ok bool) {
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
	ctxArg, state, _, ok := parseComponentCallArgs(call)
	if !ok {
		return fmt.Errorf("@%s: want %s.WithID(\"id\") and the state as arguments", expr, mp.ctx)
	}
	id, err := componentID(ctxArg, mp.ctx)
	if err != nil {
		return fmt.Errorf("@%s: %w", expr, err)
	}
	for _, prev := range componentSlots(mp.slots) {
		if id != "" && prev.id == id {
			return fmt.Errorf("@%s: the id %q is used twice", expr, id)
		}
	}
	open := strings.IndexByte(expr, '(')
	at := n.Expression.Range.From
	at.Col += uint32(open + 1)
	argText := expr[open+1 : strings.LastIndexByte(expr, ')')]
	mp.openSlot(newComponentSlot(call.Fun, id, state, newFragment(argText, at)))
	return nil
}

// componentID reads the literal id out of ctx.WithID("id"), or "" for the
// ctx alone.
func componentID(arg, ctx string) (string, error) {
	if strings.TrimSpace(arg) == ctx {
		return "", nil
	}
	call, err := gosrc.ParseCall(arg)
	if err != nil || call.Fun != ctx+".WithID" || len(call.Args) != 1 {
		return "", fmt.Errorf("want %s.WithID(\"id\") as the first argument", ctx)
	}
	id, err := strconv.Unquote(call.Args[0])
	if err != nil {
		return "", fmt.Errorf("want a literal id, got %s", call.Args[0])
	}
	if strings.ContainsAny(id, "/:") {
		return "", fmt.Errorf("an id cannot contain a slash or a colon: %q", id)
	}
	return id, nil
}
