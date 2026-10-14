// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package effect

// Attr is an attribute of a warning, with its value as text.
type Attr struct {
	Key   string
	Value string
}

// NewAttr creates an attribute from its key and value.
func NewAttr(key, value string) Attr { return Attr{Key: key, Value: value} }
