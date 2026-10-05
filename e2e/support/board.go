// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"github.com/bilus/bennu"
)

// cell is a nested component's state: one count.
type cell struct {
	Count int
}

func (c *cell) Inc(lv bennu.Ctx) { c.Count++ }

// board is the page state: a cell on each side.
type board struct {
	Left, Right cell
}

func mountBoard(bennu.Ctx) (*board, error) {
	return &board{}, nil
}
