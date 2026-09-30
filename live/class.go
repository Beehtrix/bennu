// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"context"
	"fmt"
	"strings"

	"github.com/a-h/templ"
	"github.com/bilus/live-templ/tree"
)

// Classes converts class attribute values to class names according to
// templ's rules.
func Classes(classes ...any) string {
	if len(classes) == 1 {
		// A single plain or toggled class name needs no maps to produce
		// the same result as templ.
		switch c := classes[0].(type) {
		case string:
			return c
		case templ.KeyValue[string, bool]:
			if c.Value {
				return c.Key
			}
			return ""
		}
	}
	return templ.CSSClasses(classes).String()
}

// CSS uses templ to render style elements for CSS components in classes.
func CSS(ctx context.Context, classes ...any) tree.Markup {
	if plainClasses(classes) {
		return ""
	}
	var b strings.Builder
	if err := templ.RenderCSSItems(ctx, &b, classes...); err != nil {
		panic(fmt.Sprintf("live: internal error: RenderCSSItems fails only on a write, a strings.Builder fails no write, and it returned %v", err))
	}
	return tree.Raw(b.String())
}

// plainClasses reports whether every value is a plain or toggled class
// name, so templ has no style elements to render.
func plainClasses(classes []any) bool {
	for _, c := range classes {
		switch c.(type) {
		case string, templ.KeyValue[string, bool]:
		default:
			return false
		}
	}
	return true
}
