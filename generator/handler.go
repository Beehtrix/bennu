// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"
	"strings"

	"github.com/bilus/live-templ/gosrc"
)

// sourceElement is an element with live.On calls.
type sourceElement struct {
	name    string
	values  map[string]phxValue
	targets []handlerRef
}

// newSourceElement is a source element without values or targets yet.
func newSourceElement(name string) sourceElement {
	return sourceElement{name: name, values: map[string]phxValue{}}
}

// phxValue is a phx-value attribute's value, a literal or an expression.
type phxValue struct {
	literal string
	expr    fragment
	dynamic bool
}

// phxLiteral is a value written as text.
func phxLiteral(text string) phxValue { return phxValue{literal: text} }

// phxExpression is a value written as an expression, which fills a slot.
func phxExpression(f fragment) phxValue { return phxValue{expr: f, dynamic: true} }

// handlerRef is a live.On call's method, with the path to its receiver.
type handlerRef struct{ receiver, field, method string }

func newHandlerRef(receiver, field, method string) handlerRef {
	return handlerRef{receiver: receiver, field: field, method: method}
}

// String is the method expression from the live.On call.
func (r handlerRef) String() string {
	if r.field == "" {
		return r.receiver + "." + r.method
	}
	return r.receiver + "." + r.field + "." + r.method
}

// parseHandlerCallArgs splits a live.On call's arguments: the ctx and
// the method, false for any other count.
func parseHandlerCallArgs(call gosrc.Call) (ctx, method string, ok bool) {
	if len(call.Args) != 2 {
		return "", "", false
	}
	return call.Args[0], call.Args[1], true
}

// handlerRefOf reads the handler out of a live.On call with the
// template's ctx.
func handlerRefOf(expr, ctx string) (handlerRef, error) {
	call, err := gosrc.ParseCall(expr)
	first, method, ok := parseHandlerCallArgs(call)
	if err != nil || !strings.HasSuffix(call.Fun, ".On") || !ok {
		return handlerRef{}, fmt.Errorf("%s: want a live.On(%s, method) call", expr, ctx)
	}
	if strings.TrimSpace(first) != ctx {
		return handlerRef{}, fmt.Errorf("%s: want %s, the template's ctx, first", expr, ctx)
	}
	sel, err := gosrc.ParseSelector(method)
	if err != nil || len(sel.Path) > 2 {
		return handlerRef{}, fmt.Errorf("%s: want a method of the template's state, or of a form field in it", expr)
	}
	field := ""
	if len(sel.Path) == 2 {
		field = sel.Path[1]
	}
	return newHandlerRef(sel.Path[0], field, sel.Sel), nil
}
