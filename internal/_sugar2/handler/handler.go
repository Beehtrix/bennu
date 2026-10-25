// Package handler finds the event handler attributes of a template and rewrites them in place.
package handler

import (
	"fmt"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/gosrc"
)

// Handler holds a handler attribute, its containing list, and its parsed call: the method,
// and an argument for each of the method's parameters.
type Handler struct {
	list   *[]parser.Attribute
	attr   *parser.ExpressionAttribute
	method string
	args   []Arg
}

// Arg pairs a handler call's argument with its corresponding parameter.
type Arg struct {
	Param gosrc.Param
	Value string
}

// Lookup finds a method's signature, false when the package declares no such method.
type Lookup func(method string) (gosrc.Signature, bool)

// Parse collects handler attributes from a list and from both branches of its conditional attributes.
func Parse(list *[]parser.Attribute, lookup Lookup) ([]Handler, error) {
	var handlers []Handler
	for _, a := range *list {
		switch a := a.(type) {
		case *parser.ConditionalAttribute:
			for _, branch := range []*[]parser.Attribute{&a.Then, &a.Else} {
				inBranch, err := Parse(branch, lookup)
				if err != nil {
					return nil, err
				}
				handlers = append(handlers, inBranch...)
			}
		case *parser.ExpressionAttribute:
			if isHandlerKey(a.Key) {
				h, err := parse(list, a, lookup)
				if err != nil {
					return nil, err
				}
				handlers = append(handlers, h)
			}
		}
	}
	return handlers, nil
}

// parse reads a handler expression as a bare method, such as c.Inc, or a call
// with an argument for every parameter, including lv. It rejects calls with no arguments.
func parse(list *[]parser.Attribute, attr *parser.ExpressionAttribute, lookup Lookup) (Handler, error) {
	// TODO: Support JS calls.
	h := Handler{list: list, attr: attr}
	expr := attr.Expression.Value
	call, err := gosrc.ParseCall(expr)
	if err != nil {
		h.method = expr
		return h, nil
	}
	h.method = call.Fun
	if len(call.Args) == 0 {
		return h, fmt.Errorf("%s: write the method alone, %s, or a call with every argument", expr, call.Fun)
	}
	sig, ok := lookup(call.Fun)
	if !ok {
		return h, fmt.Errorf("cannot find the parameters of %s in the package", call.Fun)
	}
	if len(call.Args) != len(sig.Params) {
		return h, fmt.Errorf("%s takes %d arguments, not %d", call.Fun, len(sig.Params), len(call.Args))
	}
	for i, v := range call.Args {
		h.args = append(h.args, Arg{Param: sig.Params[i], Value: v})
	}
	return h, nil
}

// isHandlerKey reports whether an attribute starts with phx- but not phx-value-.
func isHandlerKey(key parser.AttributeKey) bool {
	k := key.String()
	return strings.HasPrefix(k, "phx-") && !strings.HasPrefix(k, "phx-value-")
}

// Method returns the handler's method exactly as written, such as c.Inc.
func (h Handler) Method() string {
	return h.method
}

// Args returns the call's arguments paired with their parameters.
func (h Handler) Args() []Arg {
	return h.args
}

// Set changes the handler's expression to expr.
func (h Handler) Set(expr string) {
	h.attr.Expression.Value = expr
}

// AddValues inserts the method's value attributes after the handler in its list, rejecting keys already in the list.
func (h Handler) AddValues(attrs []*parser.ExpressionAttribute) error {
	for _, v := range attrs {
		if hasAttribute(*h.list, v.Key) {
			return fmt.Errorf("%s: an argument to the event handler method %s produces a duplicate value attribute %s", h.attr.Expression.Value, h.method, v.Key.String())
		}
	}
	at := slices.Index(*h.list, parser.Attribute(h.attr)) + 1
	for i, v := range attrs {
		*h.list = slices.Insert(*h.list, at+i, parser.Attribute(v))
	}
	return nil
}

// hasAttribute reports whether any attribute has the given key.
func hasAttribute(attrs []parser.Attribute, key parser.AttributeKey) bool {
	for _, a := range attrs {
		switch a := a.(type) {
		case *parser.ConstantAttribute:
			if a.Key.String() == key.String() {
				return true
			}
		case *parser.ExpressionAttribute:
			if a.Key.String() == key.String() {
				return true
			}
		}
	}
	return false
}
