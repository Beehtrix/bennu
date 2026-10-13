// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc

import (
	"reflect"
	"slices"
)

// Type is a named type with its methods and, for a struct, its fields.
type Type struct {
	name       string
	methods    map[string]Signature
	fields     []Field // declaration order keeps a generated file the same on every run
	underlying TypeRef // the type in the declaration, with an empty Text for a type without one
}

func newType(name string) Type { return Type{name: name, methods: map[string]Signature{}} }

// Name returns the type's name.
func (t Type) Name() string { return t.name }

// Method reports a method's signature, and whether the type declares the
// method.
func (t Type) Method(name string) (Signature, bool) {
	sig, ok := t.methods[name]
	return sig, ok
}

func (t *Type) addMethod(sig Signature) { t.methods[sig.name] = sig }

// Field is a struct field. An embedded field has its type's name.
type Field struct {
	Name     string
	Type     TypeRef
	Tag      reflect.StructTag
	embedded bool
}

func newField(name string, typ TypeRef, embedded bool, tag reflect.StructTag) Field {
	return Field{Name: name, Type: typ, Tag: tag, embedded: embedded}
}

// field reports a field's declaration, and whether the struct declares the field.
func (t Type) field(name string) (Field, bool) {
	for _, f := range t.fields {
		if f.Name == name {
			return f, true
		}
	}
	return Field{}, false
}

func (t *Type) addField(f Field) { t.fields = append(t.fields, f) }

// Fields is the struct's fields in declaration order.
func (t Type) Fields() []Field { return slices.Clone(t.fields) }

// Embeds reports whether the struct embeds name, from the package at path, by value.
func (t Type) Embeds(path, name string) bool {
	for _, f := range t.fields {
		if f.embedded && !f.Type.Pointer && f.Type.Path == path && f.Type.Name == name {
			return true
		}
	}
	return false
}
