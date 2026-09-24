// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// cell is a nested component's state: one count.
type cell struct {
	Count int
}

func (c *cell) Inc(lv live.Ctx) { c.Count++ }

// board is the page state: a cell on each side.
type board struct {
	Left, Right cell
}

func mountBoard(live.Ctx) (*board, error) {
	return &board{}, nil
}

func boardComponent(lv live.Ctx, b *board) live.Component {
	return component.Must(component.New(
		boardPage(lv, b).Render,
		func(context.Context) (*tree.Tree, error) {
			return boardPageTree(lv, b)
		},
	))
}
