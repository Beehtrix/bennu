// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/tree"
)

// NewKeys creates the set of keys a dead render checks a loop against.
func NewKeys() *tree.Keys { return tree.NewKeys() }

// RowID forwards the name and keys to component.RowID.
func RowID(name string, keys ...any) string { return component.RowID(name, keys...) }
