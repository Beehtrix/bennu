// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"strings"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/tree"
)

// NewKeys creates the set of keys a dead render checks a loop against.
func NewKeys() *tree.Keys { return tree.NewKeys() }

// RowID joins the loop's name and the escaped keys into a row id.
func RowID(name string, keys ...any) string {
	var b strings.Builder
	b.WriteString(name)
	for _, key := range keys {
		b.WriteString("[" + component.KeySegment(key) + "]")
	}
	return b.String()
}
