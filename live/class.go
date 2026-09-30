// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"context"
	"fmt"
	"strings"

	"github.com/a-h/templ"
	"github.com/bilus/live-templ/tree"
)

// Classes joins a class attribute's values into class names, by templ's
// rules.
func Classes(classes ...any) string {
	if len(classes) == 1 {
		// One class name, or one toggled class name, gives templ's result
		// without templ's maps.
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

// CSS renders the style elements of the CSS components in classes, through templ.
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

// plainClasses reports whether classes holds class names alone, for which
// templ renders no style element.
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
