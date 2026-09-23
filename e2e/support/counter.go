// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// counter is the page state: one count, and nothing else.
type counter struct {
	Count int
}

func mountCounter(live.Ctx) (*counter, error) {
	return &counter{}, nil
}

// The buttons name these two handlers.
func (c *counter) Inc(lv live.Ctx) { c.Count++ }

func (c *counter) Dec(lv live.Ctx) { c.Count-- }

func counterComponent(lv live.Ctx, c *counter) live.Component {
	return component.Must(component.New(
		counterPage(lv, c).Render,
		func(context.Context) (*tree.Tree, error) {
			return counterPageTree(lv, c)
		},
	))
}
