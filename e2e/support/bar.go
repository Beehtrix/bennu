// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"github.com/bilus/live-templ/live"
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
