// Package handler finds and rewrites event handler attributes within a template.
package handler

import (
	"fmt"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/_sugar2/gocode"
	"github.com/bilus/bennu/internal/_sugar2/scope"
)

// Handler holds a handler attribute, the attribute list of its element or branch,
// the scope containing it, and the parsed call.
type Handler struct {
	element string // name of the element, for example form
	list    *[]parser.Attribute
	attr    *parser.ExpressionAttribute
	Scope   *scope.Scope
	Call    gocode.Call
	Key     string // Key combines the method name with the form field decoded by a form's change or submit event
}

// find gathers a list's handler attributes, including those in either branch of conditional attributes.
func find(element string, list *[]parser.Attribute) []Handler {
	var handlers []Handler
	for _, a := range *list {
		switch a := a.(type) {
		case *parser.ConditionalAttribute:
			handlers = append(handlers, find(element, &a.Then)...)
			handlers = append(handlers, find(element, &a.Else)...)
		case *parser.ExpressionAttribute:
			if isHandlerKey(a.Key) {
				handlers = append(handlers, Handler{element: element, list: list, attr: a})
			}
		}
	}
	return handlers
}

// isHandlerKey checks whether an attribute key begins with phx- and excludes phx-value-.
func isHandlerKey(key parser.AttributeKey) bool {
	k := key.String()
	return strings.HasPrefix(k, "phx-") && !strings.HasPrefix(k, "phx-value-")
}

// Expr returns the original text of the handler expression, such as c.Inc or c.Set(lv, 1).
func (h Handler) Expr() string {
	return h.attr.Expression.Value
}

// Element returns the handler's element name, for example form.
func (h Handler) Element() string {
	return h.element
}

// Event returns the handler's event by removing phx- from the attribute name: click, change or submit.
func (h Handler) Event() string {
	return strings.TrimPrefix(h.attr.Key.String(), "phx-")
}

// update replaces the handler expression with expr.
func (h Handler) update(expr string) {
	h.attr.Expression.Value = expr
}

// addValues adds the method's value attributes just after the handler in its list, unless a key is already present.
func (h Handler) addValues(attrs []*parser.ExpressionAttribute) error {
	for _, v := range attrs {
		if hasAttribute(*h.list, v.Key) {
			return fmt.Errorf("%s: an argument to the event handler method %s produces a duplicate value attribute %s", h.attr.Expression.Value, h.Call.Method, v.Key.String())
		}
	}
	at := slices.Index(*h.list, parser.Attribute(h.attr)) + 1
	for i, v := range attrs {
		*h.list = slices.Insert(*h.list, at+i, parser.Attribute(v))
	}
	return nil
}

// hasAttribute checks for an attribute with the given key.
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
