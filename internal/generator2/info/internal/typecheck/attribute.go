package typecheck

import (
	"fmt"
	"strings"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/phoenix"
)

// AttributeKind is how templ writes an attribute whose value is an expression.
type AttributeKind int

const (
	// ValueAttribute holds escaped text between quotes.
	ValueAttribute AttributeKind = iota
	// EventAttribute has the name of one of the client's event bindings.
	EventAttribute
	// URLAttribute holds a value that templ's URL sanitizer reads first.
	URLAttribute
	// ClassAttribute holds a list of classes.
	ClassAttribute
	// StyleAttribute holds a list of style values.
	StyleAttribute
	// ScriptAttribute holds a call of a templ script.
	ScriptAttribute
)

// KindOfAttribute returns the kind of an attribute of the element. It
// returns an error for a phx- name that bennu refuses.
//
//	<button phx-click={ c.Inc }>       EventAttribute
//	<button phx-value-id={ c.ID }>     ValueAttribute
//	<a href={ c.Link }>                URLAttribute
//	<img src={ c.Picture }>            ValueAttribute
//	<button phx-clck={ c.Inc }>        an error
func KindOfAttribute(el *parser.Element, a *parser.ExpressionAttribute) (AttributeKind, error) {
	key := a.Key.String()
	// The client reads the text of every binding that holds no event.
	switch phoenix.KindOfBinding(key) {
	case phoenix.EventBinding:
		return EventAttribute, nil
	case phoenix.ParamBinding, phoenix.OptionBinding:
		return ValueAttribute, nil
	case phoenix.CommandBinding:
		// TODO(bilus): Add support for JS commands.
		return ValueAttribute, fmt.Errorf("the attribute %s is not supported", key)
	case phoenix.UnknownBinding:
		return ValueAttribute, fmt.Errorf("the attribute %s is not a LiveView binding", key)
	case phoenix.NoBinding:
	}
	switch {
	case key == "class":
		return ClassAttribute, nil
	case key == "style":
		return StyleAttribute, nil
	case strings.HasPrefix(key, "on"), strings.HasPrefix(key, "hx-on:"):
		return ScriptAttribute, nil
	case isURLAttribute(el.Name, key):
		return URLAttribute, nil
	}
	return ValueAttribute, nil
}

// isURLAttribute reports whether templ passes the attribute's value through
// its URL sanitizer. The list is templ's own.
func isURLAttribute(element, key string) bool {
	switch element {
	case "a", "link":
		return key == "href"
	case "form":
		return key == "action"
	case "object":
		return key == "data"
	}
	return false
}
