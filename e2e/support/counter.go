// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import "github.com/bilus/bennu"

// counter is the page state: one count, and nothing else.
type counter struct {
	Count int
}

func mountCounter(bennu.Ctx) (*counter, error) {
	return &counter{}, nil
}

// The buttons name these two handlers.
func (c *counter) Inc(lv bennu.Ctx) { c.Count++ }

func (c *counter) Dec(lv bennu.Ctx) { c.Count-- }
