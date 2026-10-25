// Package handler finds and rewrites event handler attributes within a template.
package handler

import (
	"fmt"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
)

// Handler stores a handler attribute and the element or branch attribute list containing it.
type Handler struct {
	element string // name of the element, for example form
	list    *[]parser.Attribute
	attr    *parser.ExpressionAttribute
}

// Parse gathers a list's handler attributes, including those in either branch of conditional attributes.
func Parse(element string, list *[]parser.Attribute) []Handler {
	var handlers []Handler
	for _, a := range *list {
		switch a := a.(type) {
		case *parser.ConditionalAttribute:
			handlers = append(handlers, Parse(element, &a.Then)...)
			handlers = append(handlers, Parse(element, &a.Else)...)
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

// Update replaces the handler expression with expr.
func (h Handler) Update(expr string) {
	h.attr.Expression.Value = expr
}

// AddValues adds the method's value attributes just after the handler in its list, unless a key is already present.
func (h Handler) AddValues(method string, attrs []*parser.ExpressionAttribute) error {
	for _, v := range attrs {
		if hasAttribute(*h.list, v.Key) {
			return fmt.Errorf("%s: an argument to the event handler method %s produces a duplicate value attribute %s", h.attr.Expression.Value, method, v.Key.String())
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
