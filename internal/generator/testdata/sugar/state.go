// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package fixture

import "github.com/bilus/bennu"

// C is a nested component's state with three handlers.
type C struct{ ID, N int }

func (c *C) Inc(lv bennu.Ctx) { c.N++ }

func (c *C) Set(lv bennu.Ctx, n int) { c.N = n }

func (c *C) Tick() { c.N++ }

// R is a row of a grid.
type R struct{ ID int }

// S is a page state with one nested C, rows and items.
type S struct {
	Left  C
	Rows  []*R
	Items []*C
}
