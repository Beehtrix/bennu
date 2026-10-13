// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package forminfo

import (
	"reflect"
	"strings"
)

// Tags holds a field's tags under the library's three keys.
type Tags struct {
	InputName string // the form: tag
	Value     string // the value: tag
	Rules     string // the validate: tag
}

// ParseTags reads a field's tags from its struct tag.
func ParseTags(tag reflect.StructTag) Tags {
	return Tags{InputName: tag.Get("form"), Value: tag.Get("value"), Rules: tag.Get("validate")}
}

// IsList reports whether the input name ends in [], a list input.
func (t Tags) IsList() bool { return strings.HasSuffix(t.InputName, "[]") }
