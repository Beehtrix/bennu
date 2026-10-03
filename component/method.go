// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package component

import (
	"fmt"
	"go/token"
	"strings"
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
	ID       ID
	BaseType BaseType
}

// NewReceiver pairs a component id with a receiver base type.
func NewReceiver(id ID, base BaseType) Receiver {
	return Receiver{ID: id, BaseType: base}
}

// String returns ID/BaseType, omitting the id and slash for the page itself.
func (r Receiver) String() string {
	if r.ID.IsEmpty() {
		return r.BaseType.String()
	}
	return r.ID.String() + "/" + r.BaseType.String()
}

// Method is a handler method of a receiver, such as Left/Profile:Validate.
type Method struct {
	Receiver
	Name string
}

// NewMethod returns a receiver's method.
func NewMethod(recv Receiver, name string) (Method, error) {
	if err := checkPart("a method name", name); err != nil {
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
	return m.Receiver.String() + ":" + m.Name
}

// ParseMethod returns the method that an event name names.
func ParseMethod(name string) (Method, error) {
	prefix, method, ok := strings.Cut(name, ":")
	if !ok {
		return Method{}, fmt.Errorf("event %q: want Type:Method", name)
	}
	parts := strings.Split(prefix, "/")
	id, err := NewID(parts[:len(parts)-1]...)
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

// NewMethodFromFunc returns the method behind a method value, from runtime.FuncForPC's name.
func NewMethodFromFunc(id ID, name string) (Method, error) {
	full, ok := strings.CutSuffix(name, "-fm")
	dot := strings.LastIndexByte(full, '.')
	if !ok || dot < 0 {
		return Method{}, fmt.Errorf("%s: not a method value", name)
	}
	base, err := NewBaseType(receiverType(full[:dot]))
	if err != nil {
		return Method{}, fmt.Errorf("%s: %w", name, err)
	}
	m, err := NewMethod(NewReceiver(id, base), full[dot+1:])
	if err != nil {
		return Method{}, fmt.Errorf("%s: %w", name, err)
	}
	return m, nil
}

// receiverType strips the package, pointer and type arguments from a runtime receiver name.
func receiverType(recv string) string {
	if strings.HasSuffix(recv, ")") {
		recv = strings.TrimSuffix(recv[strings.LastIndex(recv, "(*")+len("(*"):], ")")
	} else {
		recv = strings.TrimSuffix(recv, "[...]")
		recv = recv[strings.LastIndexByte(recv, '.')+1:]
	}
	return strings.TrimSuffix(recv, "[...]")
}
