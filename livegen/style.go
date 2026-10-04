// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livegen

import templruntime "github.com/a-h/templ/runtime"

// Style renders a style attribute's values the way templ writes them.
func Style(values ...any) (string, error) {
	return templruntime.SanitizeStyleAttributeValues(values...)
}
