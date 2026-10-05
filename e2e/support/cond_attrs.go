// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"github.com/bilus/bennu"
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
func mountCondAttrs(bennu.Ctx) (*condAttrs, error) { return newCondAttrs(), nil }

// Toggle flips On.
func (c *condAttrs) Toggle(lv bennu.Ctx) { c.On = !c.On }

// ModeB sets the mode to b.
func (c *condAttrs) ModeB(lv bennu.Ctx) { c.Mode = "b" }

// Pick selects the row's item.
func (c *condAttrs) Pick(lv bennu.Ctx, item string) { c.Selected = item }

// Inc increments the count.
func (c *condAttrs) Inc(lv bennu.Ctx) { c.Count++ }

// Add adds n to the count.
func (c *condAttrs) Add(lv bennu.Ctx, n int) { c.Count += n }
