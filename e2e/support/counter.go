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

// TODO: hand-written until the generator port arrives. livegen will
// emit both functions from counter.templ, with the same split.
func counterComponent(c *counter) component.Component {
	return component.New(
		counterPage(c.Count).Render,
		func(ctx context.Context) (*tree.Tree, error) {
			return counterPageTree(ctx, c.Count)
		},
	)
}

func counterPageTree(ctx context.Context, count int) (*tree.Tree, error) {
	t := tree.New([]string{
		`<div id="counter"><span class="count">`,
		`</span></div>`,
	})
	t.Set(0, strconv.Itoa(count))
	return t, nil
}
