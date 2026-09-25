// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package fixture

import "github.com/bilus/live-templ/live"

// C is a nested component's state with three handlers.
type C struct{ N int }

func (c *C) Inc(lv live.Ctx) { c.N++ }

func (c *C) Set(lv live.Ctx, n int) { c.N = n }

func (c *C) Tick() { c.N++ }

// S is a page state with one nested C.
type S struct{ Left C }
