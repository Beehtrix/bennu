// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livegen

import (
	"fmt"
	"strings"

	"github.com/a-h/templ"
	"github.com/bilus/bennu/internal/interpreter"
	"github.com/bilus/bennu/internal/tree"
)

// ClassAttr returns a class attribute's style elements and class names, by templ's rules.
// It takes lv as a Ctx, not as a context.Context, so a call copies no lv to the heap.
func ClassAttr(lv interpreter.Ctx, classes ...any) (tree.Markup, string) {
	if len(classes) == 1 {
		// A single plain or toggled class name needs no maps to produce
		// the same result as templ.
		switch c := classes[0].(type) {
		case string:
			return "", c
		case templ.KeyValue[string, bool]:
			if c.Value {
				return "", c.Key
			}
			return "", ""
		}
	}
	names := templ.CSSClasses(classes).String()
	if plainClasses(classes) {
		return "", names
	}
	var b strings.Builder
	if err := templ.RenderCSSItems(lv, &b, classes...); err != nil {
		panic(fmt.Sprintf("live: internal error: RenderCSSItems fails only on a write, a strings.Builder fails no write, and it returned %v", err))
	}
	return tree.Raw(b.String()), names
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
