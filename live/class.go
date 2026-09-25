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
	return templ.CSSClasses(classes).String()
}

// CSS renders the style elements of the CSS components in classes, through templ.
func CSS(ctx context.Context, classes ...any) tree.Markup {
	var b strings.Builder
	if err := templ.RenderCSSItems(ctx, &b, classes...); err != nil {
		panic(fmt.Sprintf("live: internal error: RenderCSSItems fails only on a write, a strings.Builder fails no write, and it returned %v", err))
	}
	return tree.Raw(b.String())
}
