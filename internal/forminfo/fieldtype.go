// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package forminfo

import "reflect"

// FieldType is a field's type as the library reads it.
type FieldType struct {
	text string       // the type as written, for messages
	kind reflect.Kind // the type's kind
	elem reflect.Kind // the element's kind behind a pointer or in a slice, reflect.Invalid otherwise
}

// NewFieldType returns a field type, keeping elem for a pointer or a slice alone.
func NewFieldType(text string, kind, elem reflect.Kind) FieldType {
	if kind != reflect.Pointer && kind != reflect.Slice {
		elem = reflect.Invalid
	}
	return FieldType{text: text, kind: kind, elem: elem}
}

// Text returns the type as written, for messages.
func (t FieldType) Text() string { return t.text }

// Kind returns the type's kind.
func (t FieldType) Kind() reflect.Kind { return t.kind }

// Elem returns the element's kind behind a pointer or in a slice, reflect.Invalid otherwise.
func (t FieldType) Elem() reflect.Kind { return t.elem }

// Basic returns the kind behind a pointer or a slice, or the type's kind.
func (t FieldType) Basic() reflect.Kind {
	if t.kind == reflect.Pointer || t.kind == reflect.Slice {
		return t.elem
	}
	return t.kind
}
