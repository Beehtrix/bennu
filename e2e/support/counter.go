// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"
	"strconv"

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
func (c *counter) Inc() { c.Count++ }

func (c *counter) Dec() { c.Count-- }

// TODO: hand-written until the generator port arrives. livegen will
// emit both functions from counter.templ, with the same statics.
func counterComponent(c *counter) component.Component {
	return component.Must(component.New(
		counterPage(c).Render,
		func(ctx context.Context) (*tree.Tree, error) {
			return counterPageTree(ctx, c)
		},
	))
}

func counterPageTree(ctx context.Context, c *counter) (*tree.Tree, error) {
	t := tree.New([]string{
		`<div id="counter"><span class="count">`,
		`</span> <button phx-click="Dec">-</button> <button phx-click="Inc">+</button></div>`,
	})
	t.Set(0, strconv.Itoa(c.Count))
	return t, nil
}
