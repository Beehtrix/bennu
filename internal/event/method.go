// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package event

import (
	"fmt"
	"go/token"
	"strings"

	"github.com/bilus/bennu/internal/livectx"
)

// BaseType names a receiver base type without its package, pointer or type arguments.
type BaseType struct{ name string }

// NewBaseType creates a base type from a Go identifier or returns an error.
func NewBaseType(name string) (BaseType, error) {
	if !token.IsIdentifier(name) {
		return BaseType{}, fmt.Errorf("a receiver base type must be an identifier, not %q", name)
	}
	return BaseType{name: name}, nil
}

// String returns the unqualified base type name.
func (b BaseType) String() string { return b.name }

// Receiver identifies a value of a base type within a component.
type Receiver struct {
	ID       livectx.ID
	BaseType BaseType
}

// NewReceiver pairs a component id with a receiver base type.
func NewReceiver(id livectx.ID, base BaseType) Receiver {
	return Receiver{ID: id, BaseType: base}
}

// String returns ID/BaseType, omitting the id and slash for the page itself.
func (r Receiver) String() string {
	return Name(r.ID, r.BaseType.String())
}

// Method is a handler method of a receiver, such as Left/Profile:Validate.
type Method struct {
	Receiver
	Name string
}

// NewMethod returns a receiver's method.
func NewMethod(recv Receiver, name string) (Method, error) {
	if err := livectx.CheckPart("a method name", name); err != nil {
		return Method{}, err
	}
	return Method{Receiver: recv, Name: name}, nil
}

// Key returns the method's key in its receiver's own dispatch table.
func (m Method) Key() string {
	return m.BaseType.String() + ":" + m.Name
}

// String returns the event name.
func (m Method) String() string {
	return Name(m.ID, m.Key())
}

// Name returns the event name of a table's key under the id, the key alone on the page.
func Name(id livectx.ID, key string) string {
	if id.IsEmpty() {
		return key
	}
	return id.String() + "/" + key
}

// TargetMethod returns the target method of an event name.
func TargetMethod(name string) (Method, error) {
	prefix, method, ok := strings.Cut(name, ":")
	if !ok {
		return Method{}, fmt.Errorf("event %q: want Type:Method", name)
	}
	parts := strings.Split(prefix, "/")
	id, err := livectx.NewID(parts[:len(parts)-1]...)
	if err != nil {
		return Method{}, fmt.Errorf("event %q: %w", name, err)
	}
	base, err := NewBaseType(parts[len(parts)-1])
	if err != nil {
		return Method{}, fmt.Errorf("event %q: %w", name, err)
	}
	m, err := NewMethod(NewReceiver(id, base), method)
	if err != nil {
		return Method{}, fmt.Errorf("event %q: %w", name, err)
	}
	return m, nil
}
