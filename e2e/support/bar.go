// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// bar is a page state whose width is a CSS component's argument.
type bar struct {
	Width int
}

// Grow widens the bar by 50 pixels.
func (b *bar) Grow(lv live.Ctx) { b.Width += 50 }

func mountBar(live.Ctx) (*bar, error) {
	return &bar{Width: 100}, nil
}

func barComponent(lv live.Ctx, b *bar) live.Component {
	return component.Must(component.New(
		barPage(lv, b).Render,
		func(context.Context) (*tree.Tree, error) {
			return barPageTree(lv, b)
		},
	))
}
