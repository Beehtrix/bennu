// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package event

import (
	"fmt"
	"go/token"
	"maps"
	"net/url"
	"strings"

	"github.com/bilus/bennu/internal/livectx"
)

// Method is a handler method of a component, such as Box.Billing:Validate?for=Billing.
type Method struct {
	id     livectx.ID // the component's, empty for the page
	name   string
	params url.Values // nil without parameters
}

// NewMethod returns a component's method, or none for "".
func NewMethod(id livectx.ID, name string) (Method, error) {
	if name == "" {
		return Method{id: id}, nil
	}
	if err := livectx.CheckPart("a method name", name); err != nil {
		return Method{}, err
	}
	if !token.IsIdentifier(name) {
		return Method{}, fmt.Errorf("a method name must be an identifier, not %q", name)
	}
	return Method{id: id, name: name}, nil
}

// WithParam returns the method with the parameter set to the value.
func (m Method) WithParam(key, value string) Method {
	params := maps.Clone(m.params)
	if params == nil {
		params = url.Values{}
	}
	params.Set(key, value)
	m.params = params
	return m
}

// Key returns the method's key in its component's dispatch table.
func (m Method) Key() string {
	if len(m.params) == 0 {
		return m.name
	}
	return m.name + "?" + m.params.Encode()
}

// String returns the event name.
func (m Method) String() string {
	return Name(m.id, m.Key())
}

// Name returns the event name of a table's key under the id, the key alone on the page.
func Name(id livectx.ID, key string) string {
	if id.IsEmpty() {
		return key
	}
	return id.String() + ":" + key
}

// TargetMethod returns the target method of an event name.
func TargetMethod(name string) (Method, error) {
	text, rest, under := strings.Cut(name, ":") // no id holds a colon
	if !under {
		text, rest = "", name // a method of the page
	}
	id, err := livectx.ParseID(text)
	if err != nil {
		return Method{}, fmt.Errorf("event %q: %w", name, err)
	}
	method, query, _ := strings.Cut(rest, "?")
	m, err := NewMethod(id, method)
	if err != nil {
		return Method{}, fmt.Errorf("event %q: %w", name, err)
	}
	params, err := url.ParseQuery(query)
	if err != nil {
		return Method{}, fmt.Errorf("event %q: %w", name, err)
	}
	if len(params) > 0 {
		m.params = params
	}
	return m, nil
}
