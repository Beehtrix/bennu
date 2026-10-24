package sugar2

import (
	"fmt"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/gosrc"
)

// eventHandler is a handler attribute and the element that holds it.
type eventHandler struct {
	el   *parser.Element
	attr *parser.ExpressionAttribute
}

// parseEventHandlers extracts the element's handler attributes, phx-value-* excluded.
func parseEventHandlers(e *parser.Element) []eventHandler {
	var handlers []eventHandler
	for _, a := range e.Attributes {
		if x, ok := a.(*parser.ExpressionAttribute); ok && isHandlerKey(x.Key) {
			handlers = append(handlers, eventHandler{el: e, attr: x})
		}
	}
	return handlers
}

// isHandlerKey reports a phx-* attribute other than a phx-value-* one.
func isHandlerKey(key parser.AttributeKey) bool {
	k := key.String()
	return strings.HasPrefix(k, "phx-") && !strings.HasPrefix(k, "phx-value-")
}

// Call returns the handler's call: its method, and the arguments, none for a bare method.
func (h eventHandler) Call() gosrc.Call {
	// TODO: Support JS calls.
	call, err := gosrc.ParseCall(h.attr.Expression.Value)
	if err != nil {
		return gosrc.Call{Fun: h.attr.Expression.Value}
	}
	return call
}

// set replaces the handler's expression.
func (h eventHandler) set(expr string) {
	h.attr.Expression.Value = expr
}

// addValues puts the value attributes after the handler, and rejects a key the element already has.
func (h eventHandler) addValues(attrs []*parser.ExpressionAttribute) error {
	for _, v := range attrs {
		if hasAttribute(h.el.Attributes, v.Key.String()) {
			return fmt.Errorf("%s: the element and the call both give %s", h.attr.Expression.Value, v.Key.String())
		}
	}
	at := slices.Index(h.el.Attributes, parser.Attribute(h.attr)) + 1
	for i, v := range attrs {
		h.el.Attributes = slices.Insert(h.el.Attributes, at+i, parser.Attribute(v))
	}
	return nil
}

// hasAttribute reports whether the attributes hold the key.
func hasAttribute(attrs []parser.Attribute, key string) bool {
	for _, a := range attrs {
		switch a := a.(type) {
		case *parser.ConstantAttribute:
			if a.Key.String() == key {
				return true
			}
		case *parser.ExpressionAttribute:
			if a.Key.String() == key {
				return true
			}
		}
	}
	return false
}
