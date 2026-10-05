// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package fixture

type base struct{}

// Reset takes no lv and is promoted to T through base.
func (b *base) Reset() {}

type T struct{ base }
