// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// cond holds the conditionals page's state.
type cond struct {
	Mode  string
	Count int
	On    bool
}

// mountCond initializes the page with mode "a".
func mountCond(live.Ctx) (*cond, error) { return &cond{Mode: "a"}, nil }

// ModeA selects the first branch.
func (c *cond) ModeA(lv live.Ctx) { c.Mode = "a" }

// ModeB selects the else if branch.
func (c *cond) ModeB(lv live.Ctx) { c.Mode = "b" }

// ModeNone selects the else branch.
func (c *cond) ModeNone(lv live.Ctx) { c.Mode = "" }

// Inc increments the count displayed in the first branch.
func (c *cond) Inc(lv live.Ctx) { c.Count++ }

// Toggle flips On for the if without an else.
func (c *cond) Toggle(lv live.Ctx) { c.On = !c.On }

func condComponent(lv live.Ctx, c *cond) live.Component {
	return component.Must(component.New(
		func(context.Context) (*tree.Tree, error) { return condPageTree(lv, c) },
	))
}
