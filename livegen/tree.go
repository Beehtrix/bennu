// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livegen

import (
	"fmt"

	"github.com/bilus/bennu/internal/tree"
	"github.com/bilus/bennu/stream"
)

// Tree is the render tree a tree function returns.
type Tree = tree.Tree

// Text escapes a template expression's value for a slot, as templ does.
func Text[T tree.Stringable](v T) tree.Markup { return tree.Text(v) }

// String returns the text of a template expression's value with a String method.
func String[T fmt.Stringer](v T) string { return v.String() }

// Raw puts markup a caller escaped itself into a slot.
func Raw(s string) tree.Markup { return tree.Raw(s) }

// If writes s for a boolean attribute when the condition holds, nothing otherwise.
func If(cond bool, s string) tree.Markup { return tree.If(cond, s) }

// New creates a tree over the statics, each slot holding empty markup.
func New(statics []string) *Tree { return tree.New(statics) }

// NewRoot creates a tree marked as a row's one element.
func NewRoot(statics []string) *Tree { return tree.NewRoot(statics) }

// NewList creates an empty list of rows over the statics.
func NewList(statics []string) *tree.List { return tree.NewList(statics) }

// NewRow creates a row over the list's statics, for the row's Add.
func NewRow(l *tree.List) *tree.Row { return l.Row() }

// NewStreamList creates a stream's list over the statics, with the batch's operations.
func NewStreamList(statics []string, ops stream.Ops) *tree.List {
	inserts := make([]tree.Insert, 0, len(ops.Inserts))
	for _, in := range ops.Inserts {
		inserts = append(inserts, tree.NewInsert(in.ID, in.At, in.Limit, in.UpdateOnly))
	}
	return tree.NewStreamList(statics, tree.NewStreamOps(ops.Ref, inserts, ops.Deletes, ops.Reset))
}
