// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"github.com/bilus/bennu"
	"github.com/bilus/bennu/e2e/support/remote"
)

// walk is the page state: the hand under the id Hand.
type walk struct {
	Hand remote.Hand
}

func mountWalk(bennu.Ctx) (*walk, error) {
	return &walk{}, nil
}
