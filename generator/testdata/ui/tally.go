// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package ui

import "github.com/bilus/live-templ/live"

// Tally counts calls of Inc in N.
type Tally struct{ N int }

func (t *Tally) Inc(lv live.Ctx) { t.N++ }
