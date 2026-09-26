// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package component

import (
	"fmt"
	"strings"
)

// Receiver is a value of one type inside a component, such as Left/Profile.
type Receiver struct {
	ID   ID
	Type string
}

// NewReceiver returns the receiver of a type inside a component.
func NewReceiver(id ID, typ string) (Receiver, error) {
	if err := checkPart("a receiver type", typ); err != nil {
		return Receiver{}, err
	}
	return Receiver{ID: id, Type: typ}, nil
}

// String joins the id and the type by a slash.
func (r Receiver) String() string {
	if r.ID.IsEmpty() {
		return r.Type
	}
	return r.ID.String() + "/" + r.Type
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
	return m.Type + ":" + m.Name
}

// At returns the same method of a receiver in the component with an id.
func (m Method) At(id ID) Method {
	return Method{Receiver: Receiver{ID: id, Type: m.Type}, Name: m.Name}
}

// String returns the event name.
func (m Method) String() string {
	return fmt.Sprintf("%s:%s", m.Receiver, m.Name)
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
	recv, err := NewReceiver(id, parts[len(parts)-1])
	if err != nil {
		return Method{}, fmt.Errorf("event %q: %w", name, err)
	}
	m, err := NewMethod(recv, method)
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
	recv, err := NewReceiver(id, receiverType(full[:dot]))
	if err != nil {
		return Method{}, fmt.Errorf("%s: %w", name, err)
	}
	m, err := NewMethod(recv, full[dot+1:])
	if err != nil {
		return Method{}, fmt.Errorf("%s: %w", name, err)
	}
	return m, nil
}

// receiverType returns a receiver's type name without its package, pointer or type arguments.
func receiverType(recv string) string {
	if strings.HasSuffix(recv, ")") {
		recv = strings.TrimSuffix(recv[strings.LastIndex(recv, "(*")+len("(*"):], ")")
	} else {
		recv = strings.TrimSuffix(recv, "[...]")
		recv = recv[strings.LastIndexByte(recv, '.')+1:]
	}
	return strings.TrimSuffix(recv, "[...]")
}
