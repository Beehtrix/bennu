// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"github.com/bilus/bennu"
)

// cond holds the conditionals page's state.
type cond struct {
	Mode        string
	Count       int
	On          bool
	Items       []string
	Selected    string
	ShowItems   bool
	ShowCounter bool
	Counter     counter
}

// mountCond initializes the page with mode "a".
func mountCond(bennu.Ctx) (*cond, error) {
	return &cond{Mode: "a", Items: []string{"x", "y"}, ShowItems: true, ShowCounter: true}, nil
}

// ModeA selects the first branch.
func (c *cond) ModeA(lv bennu.Ctx) { c.Mode = "a" }

// ModeB selects the else if branch.
func (c *cond) ModeB(lv bennu.Ctx) { c.Mode = "b" }

// ModeNone selects the else branch.
func (c *cond) ModeNone(lv bennu.Ctx) { c.Mode = "" }

// Inc increments the count displayed in the first branch.
func (c *cond) Inc(lv bennu.Ctx) { c.Count++ }

// Toggle flips On for the if without an else.
func (c *cond) Toggle(lv bennu.Ctx) { c.On = !c.On }

// Add appends the letter after the last item, or "a" to no items.
func (c *cond) Add(lv bennu.Ctx) {
	next := "a"
	if len(c.Items) > 0 {
		next = string(rune(c.Items[len(c.Items)-1][0] + 1))
	}
	c.Items = append(c.Items, next)
}

// ToggleItems flips the if around the list of items.
func (c *cond) ToggleItems(lv bennu.Ctx) { c.ShowItems = !c.ShowItems }

// ToggleCounter flips the if around the nested counter.
func (c *cond) ToggleCounter(lv bennu.Ctx) { c.ShowCounter = !c.ShowCounter }

// Pick selects the item of a row.
func (c *cond) Pick(lv bennu.Ctx, item string) { c.Selected = item }
