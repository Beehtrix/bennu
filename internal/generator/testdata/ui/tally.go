// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package ui

import "github.com/bilus/bennu"

// Tally counts calls of Inc in N.
type Tally struct{ N int }

func (t *Tally) Inc(lv bennu.Ctx) { t.N++ }

// Duo is Pair's state, with Inner as Counter's state.
type Duo struct{ Inner Tally }
