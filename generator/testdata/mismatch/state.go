// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package fixture

import "github.com/bilus/live-templ/live"

// Name is a string, and Pick takes an int, so the witness livegen writes
// around the template's expression is a compile error.
type T struct{ Name string }

func (t *T) Pick(lv live.Ctx, n int) {}
