// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package forminfo holds the rules for a form struct's tagged fields.
package forminfo

import (
	"fmt"
	"strings"

	"github.com/bilus/bennu/internal/read"
)

// Shape is a field's type as Decode reads it.
type Shape struct {
	Basic   string // the basic type, or empty for a type of another kind
	Pointer bool
	Slice   bool
}

// NewShape returns a basic type's shape, maybe behind a pointer or in a slice.
func NewShape(basic string, pointer, slice bool) Shape {
	return Shape{Basic: basic, Pointer: pointer, Slice: slice}
}

// Field is a struct field with its tags, from reflect or the source.
type Field struct {
	Name     string
	Exported bool
	Type     string // as written, for messages
	Shape    Shape
	Input    string // the form tag
	Value    string // the value tag
}

// NewField returns a field with its type's shape and its form and value tags.
func NewField(name string, exported bool, typ string, shape Shape, input, value string) Field {
	return Field{Name: name, Exported: exported, Type: typ, Shape: shape, Input: input, Value: value}
}

// Check returns an error naming the first broken rule of a tagged field.
func Check(owner string, fields []Field) error {
	readsSlice := map[string]bool{} // each [] name, true when a slice reads it
	for _, f := range fields {
		if f.Input == "" {
			continue
		}
		if broken := f.broken(); broken != "" {
			return fmt.Errorf("%s.%s %s", owner, f.Name, broken)
		}
		if !isList(f.Input) {
			continue
		}
		slice := f.Value == ""
		if was, ok := readsSlice[f.Input]; ok && was != slice {
			return fmt.Errorf("%s reads %q both into a slice and into bools with value: tags", owner, f.Input)
		}
		readsSlice[f.Input] = slice
	}
	return nil
}

// broken names the field's broken rule, or returns empty.
func (f Field) broken() string {
	list := isList(f.Input)
	switch {
	case !f.Exported:
		return "is unexported, and Decode sets only exported fields"
	case f.Value != "" && (f.Shape != NewShape("bool", false, false) || !list):
		return fmt.Sprintf("has the tag value:%q, which needs a bool field and a name ending in []", f.Value)
	case f.Value != "":
		return ""
	case f.Shape.Slice && !list:
		return fmt.Sprintf("is a slice, so its input's name ends in [], not %q", f.Input)
	case !f.Shape.Slice && list:
		return fmt.Sprintf("reads %q, whose values need a slice or bools with value: tags", f.Input)
	case !read.Reads(f.Shape.Basic) || f.Shape.Slice && f.Shape.Basic == "bool":
		return fmt.Sprintf("has type %s, which cannot be filled", f.Type)
	}
	return ""
}

// isList reports whether the input's name ends in [].
func isList(input string) bool { return strings.HasSuffix(input, "[]") }
