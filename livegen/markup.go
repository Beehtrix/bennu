// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livegen

import (
	"context"
	"strings"

	"github.com/a-h/templ"
	"github.com/bilus/bennu/internal/tree"
)

// Markup renders a plain templ component as the markup of a tree's slot.
func Markup(ctx context.Context, c templ.Component) (tree.Markup, error) {
	var b strings.Builder
	if err := c.Render(ctx, &b); err != nil {
		return "", err
	}
	return tree.Raw(b.String()), nil
}
