// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package fixture

import "github.com/bilus/bennu"

// Name is a string, and Pick takes an int, so the witness the bennu CLI writes
// around the template's expression is a compile error.
type T struct{ Name string }

func (t *T) Pick(lv bennu.Ctx, n int) {}

// Done returns an error, which a handler may not yet do.
func (t *T) Done(lv bennu.Ctx) error { return nil }
