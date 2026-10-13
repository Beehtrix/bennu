// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package formstruct

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/bilus/bennu/internal/forminfo"
	"github.com/bilus/bennu/internal/gosrc"
)

// Struct is a form struct as the scan declares it, with its tagged fields.
type Struct struct {
	typ    gosrc.Type
	fields forminfo.Fields
}

func newStruct(typ gosrc.Type, fields forminfo.Fields) Struct {
	return Struct{typ: typ, fields: fields}
}

// Type returns the struct's declaration.
func (s Struct) Type() gosrc.Type { return s.typ }

// Fields returns the tagged fields in declaration order.
func (s Struct) Fields() forminfo.Fields { return slices.Clone(s.fields) }

// readStruct describes the form struct's tagged fields and checks them.
func readStruct(pkg gosrc.Package, t gosrc.Type) (Struct, error) {
	var fields forminfo.Fields
	for i, f := range t.Fields() {
		tags := forminfo.ParseTags(f.Tag)
		if tags.InputName == "" {
			continue
		}
		typ, err := fieldType(f.Type, pkg)
		if err != nil {
			return Struct{}, fmt.Errorf("%s.%s has type %s: %w", t.Name(), f.Name, f.Type.Text, err)
		}
		fields = append(fields, forminfo.NewField(i, f.Name, typ, tags))
	}
	if err := fields.Check(t.Name()); err != nil {
		return Struct{}, err
	}
	return newStruct(t, fields), nil
}

// fieldType resolves a field's type reference to its field type, through named types.
func fieldType(ref gosrc.TypeRef, pkg gosrc.Package) (forminfo.FieldType, error) {
	typ, err := pkg.Underlying(ref)
	if err != nil {
		return forminfo.FieldType{}, err
	}
	elem := reflect.Invalid
	if kind := typ.Kind(); kind == reflect.Pointer || kind == reflect.Slice {
		e, _ := typ.Elem() // a pointer or a slice has an element
		if e, err = pkg.Underlying(e); err != nil {
			return forminfo.FieldType{}, err
		}
		elem = e.Kind()
	}
	return forminfo.NewFieldType(ref.Text, typ.Kind(), elem), nil
}
