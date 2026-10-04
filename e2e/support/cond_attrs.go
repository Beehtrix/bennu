// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"github.com/bilus/live-templ/live"
)

// condAttrs holds the state of the conditional attributes page.
type condAttrs struct {
	On       bool
	Mode     string
	Count    int
	Items    []string
	Selected string
}

// newCondAttrs returns the page off, in mode "a", with the items x and y.
func newCondAttrs() *condAttrs { return &condAttrs{Mode: "a", Items: []string{"x", "y"}} }

// mountCondAttrs starts the page through newCondAttrs.
func mountCondAttrs(live.Ctx) (*condAttrs, error) { return newCondAttrs(), nil }

// Toggle flips On.
func (c *condAttrs) Toggle(lv live.Ctx) { c.On = !c.On }

// ModeB sets the mode to b.
func (c *condAttrs) ModeB(lv live.Ctx) { c.Mode = "b" }

// Pick selects the row's item.
func (c *condAttrs) Pick(lv live.Ctx, item string) { c.Selected = item }

// Inc increments the count.
func (c *condAttrs) Inc(lv live.Ctx) { c.Count++ }

// Add adds n to the count.
func (c *condAttrs) Add(lv live.Ctx, n int) { c.Count += n }
