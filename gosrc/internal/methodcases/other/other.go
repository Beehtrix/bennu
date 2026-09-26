// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package other declares a type that methodcases embeds from outside.
package other

// Base declares Clear in another package.
type Base struct{ N int }

// Clear resets the count.
func (b *Base) Clear() { b.N = 0 }
