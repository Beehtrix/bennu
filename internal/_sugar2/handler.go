package sugar2

import (
	"fmt"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
)

// eventHandler holds a handler attribute, its containing list, and the scope where it was found.
type eventHandler struct {
	list  *[]parser.Attribute
	attr  *parser.ExpressionAttribute
	scope *scope
}

// parseEventHandlers collects handler attributes from a list and from both branches of its conditional attributes.
func parseEventHandlers(list *[]parser.Attribute, sc *scope) []eventHandler {
	var handlers []eventHandler
	for _, a := range *list {
		switch a := a.(type) {
		case *parser.ConditionalAttribute:
			handlers = append(handlers, parseEventHandlers(&a.Then, sc)...)
			handlers = append(handlers, parseEventHandlers(&a.Else, sc)...)
		case *parser.ExpressionAttribute:
			if isHandlerKey(a.Key) {
				handlers = append(handlers, eventHandler{list: list, attr: a, scope: sc})
			}
		}
	}
	return handlers
}

// isHandlerKey reports whether an attribute starts with phx- but not phx-value-.
func isHandlerKey(key parser.AttributeKey) bool {
	k := key.String()
	return strings.HasPrefix(k, "phx-") && !strings.HasPrefix(k, "phx-value-")
}

// Expr returns the handler expression as written, such as c.Inc or c.Set(lv, 1).
func (h eventHandler) Expr() string {
	// TODO: Support JS calls.
	return h.attr.Expression.Value
}

// set changes the handler's expression to expr.
func (h eventHandler) set(expr string) {
	h.attr.Expression.Value = expr
}

// addValues inserts the method's value attributes after the handler in its list, rejecting keys already in the list.
func (h eventHandler) addValues(method string, attrs []*parser.ExpressionAttribute) error {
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
