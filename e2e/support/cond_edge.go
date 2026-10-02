// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"
	"slices"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// condEdge holds the state of the conditionals' edge-case page.
type condEdge struct {
	Mode  int
	Count int
	Items []*item
}

// newCondEdge returns the page in a mode, with a count and the items.
func newCondEdge(mode, count int, items []*item) *condEdge {
	return &condEdge{Mode: mode, Count: count, Items: items}
}

// mountCondEdge starts the page in mode 0, with the items one and two.
func mountCondEdge(live.Ctx) (*condEdge, error) {
	return newCondEdge(0, 0, []*item{{ID: 1, Title: "one"}, {ID: 2, Title: "two"}}), nil
}

// ModeTo sets the page's mode.
func (c *condEdge) ModeTo(lv live.Ctx, mode int) { c.Mode = mode }

// Inc increments the count.
func (c *condEdge) Inc(lv live.Ctx) { c.Count++ }

// Reverse reverses the items.
func (c *condEdge) Reverse(lv live.Ctx) { slices.Reverse(c.Items) }

// Clear removes every item.
func (c *condEdge) Clear(lv live.Ctx) { c.Items = nil }

// Refill puts back both items, with new titles.
func (c *condEdge) Refill(lv live.Ctx) {
	c.Items = []*item{{ID: 1, Title: "ONE"}, {ID: 2, Title: "TWO"}}
}

func condEdgeComponent(lv live.Ctx, c *condEdge) live.Component {
	return component.Must(component.New(
		func(context.Context) (*tree.Tree, error) { return condEdgePageTree(lv, c) },
	))
}
