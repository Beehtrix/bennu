// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package forminfo

import (
	"fmt"
	"go/token"
	"reflect"

	"github.com/bilus/bennu/internal/read"
)

// Field is a tagged field of a form struct.
type Field struct {
	Index int // the field's position among the struct's fields
	Name  string
	Type  FieldType
	Tags
}

// NewField returns a field from its position, its name, its type and its tags.
func NewField(index int, name string, typ FieldType, tags Tags) Field {
	return Field{Index: index, Name: name, Type: typ, Tags: tags}
}

// broken names the field's broken rule, or returns empty.
func (f Field) broken() string {
	list := f.IsList()
	switch {
	case !token.IsExported(f.Name):
		return "is unexported, so no input can fill it"
	case f.Value != "" && (f.Type.Kind() != reflect.Bool || !list):
		return fmt.Sprintf("has the tag value:%q, which needs a bool field and a name ending in []", f.Value)
	case f.Value != "":
		return ""
	case f.Type.Kind() == reflect.Slice && !list:
		return fmt.Sprintf("is a slice, so its input's name ends in [], not %q", f.InputName)
	case f.Type.Kind() != reflect.Slice && list:
		return fmt.Sprintf("reads %q, whose values need a slice or bools with value: tags", f.InputName)
	case !read.Reads(f.Type.Basic()) || f.Type.Kind() == reflect.Slice && f.Type.Basic() == reflect.Bool:
		return fmt.Sprintf("has the unsupported field type %s", f.Type.Text())
	}
	return ""
}
