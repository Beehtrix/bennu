// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"github.com/bilus/live-templ/e2e/support/remote"
	"github.com/bilus/live-templ/live"
)

// walk is the page state: the hand under the id Hand.
type walk struct {
	Hand remote.Hand
}

func mountWalk(live.Ctx) (*walk, error) {
	return &walk{}, nil
}
