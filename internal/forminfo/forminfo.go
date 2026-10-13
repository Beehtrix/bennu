// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package forminfo models a form struct's tagged fields and encapsulates their rules.
package forminfo

import (
	"fmt"
	"reflect"
)

// FromReflect returns the struct type's tagged fields in declaration order.
func FromReflect(t reflect.Type) (Fields, error) {
	if t == nil || t.Kind() != reflect.Struct {
		return nil, fmt.Errorf("forminfo: want a struct type, not %v", t)
	}
	var fields Fields
	for i := range t.NumField() {
		sf := t.Field(i)
		tags := ParseTags(sf.Tag)
		if tags.InputName == "" {
			continue
		}
		fields = append(fields, NewField(i, sf.Name, fieldTypeOf(sf.Type), tags))
	}
	return fields, nil
}

// fieldTypeOf returns t's field type as reflect reports it.
func fieldTypeOf(t reflect.Type) FieldType {
	elem := reflect.Invalid
	if k := t.Kind(); k == reflect.Pointer || k == reflect.Slice {
		elem = t.Elem().Kind()
	}
	return NewFieldType(t.String(), t.Kind(), elem)
}
