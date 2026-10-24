package sugar2

import (
	"fmt"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
)

// eventHandler describes an event handler.
type eventHandler struct {
	list *[]parser.Attribute
	attr *parser.ExpressionAttribute
}

// parseEventHandlers extracts the handler attributes of a list and of the branches of its conditional attributes.
func parseEventHandlers(list *[]parser.Attribute) []eventHandler {
	var handlers []eventHandler
	for _, a := range *list {
		switch a := a.(type) {
		case *parser.ConditionalAttribute:
			handlers = append(handlers, parseEventHandlers(&a.Then)...)
			handlers = append(handlers, parseEventHandlers(&a.Else)...)
		case *parser.ExpressionAttribute:
			if isHandlerKey(a.Key) {
				handlers = append(handlers, eventHandler{list: list, attr: a})
			}
		}
	}
	return handlers
}

// isHandlerKey reports a phx-* attribute other than a phx-value-* one.
func isHandlerKey(key parser.AttributeKey) bool {
	k := key.String()
	return strings.HasPrefix(k, "phx-") && !strings.HasPrefix(k, "phx-value-")
}

// Expr returns the handler's expression as written: c.Inc, or a call such as c.Set(lv, 1).
func (h eventHandler) Expr() string {
	// TODO: Support JS calls.
	return h.attr.Expression.Value
}

// set replaces the handler's expression.
func (h eventHandler) set(expr string) {
	h.attr.Expression.Value = expr
}

// addValues puts the method's value attributes after the handler in its list, and rejects a key the list already has.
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

// hasAttribute reports whether the attributes hold the key.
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
