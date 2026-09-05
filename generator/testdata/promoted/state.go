// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package fixture

type base struct{}

// Reset lacks the lv parameter every handler takes. It reaches T through
// the embedding, which the scan does not follow, so the compiler is the
// check.
func (b *base) Reset() {}

type T struct{ base }
