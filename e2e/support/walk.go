// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/e2e/support/remote"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// walk is the page state: the hand under the id Hand.
type walk struct {
	Hand remote.Hand
}

func mountWalk(live.Ctx) (*walk, error) {
	return &walk{}, nil
}

func walkComponent(lv live.Ctx, w *walk) live.Component {
	return component.Must(component.New(
		func(context.Context) (*tree.Tree, error) {
			return walkPageTree(lv, w)
		},
	))
}
