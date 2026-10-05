// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package methodcases holds method declarations for the comparison of DeclaringType with the runtime.
package methodcases

import "github.com/bilus/bennu/internal/gosrc/internal/methodcases/other"

// Plain declares Inc itself.
type Plain struct{ N int }

// Inc counts.
func (p *Plain) Inc() { p.N++ }

// Value declares Get with a value receiver.
type Value struct{ N int }

// Get returns the count.
func (v Value) Get() int { return v.N }

// Base declares Clear, which the types below get by promotion.
type Base struct{ N int }

// Clear resets the count.
func (b *Base) Clear() { b.N = 0 }

// Outer embeds Base by value.
type Outer struct{ Base }

// OuterPtr embeds Base by pointer.
type OuterPtr struct{ *Base }

// Deep embeds Outer, two levels above Clear.
type Deep struct{ Outer }

// Shadow embeds Base and declares its own Clear.
type Shadow struct{ Base }

// Clear hides the promoted one.
func (s *Shadow) Clear() {}

// Count is a named integer with a method.
type Count int

// Inc counts.
func (c *Count) Inc() { *c++ }

// Box is a generic type, which the scan skips.
type Box[T any] struct{ V T }

// Inc does nothing.
func (b *Box[T]) Inc() {}

// Doer is an interface with one method.
type Doer interface{ Do() }

// Impl implements Doer.
type Impl struct{}

// Do does nothing.
func (Impl) Do() {}

// Holder embeds the interface Doer.
type Holder struct{ Doer }

// Wrapped embeds a type from another package.
type Wrapped struct{ other.Base }

// Also declares a second Clear.
type Also struct{}

// Clear does nothing.
func (a *Also) Clear() {}

// Twice embeds two types with Clear, so selecting Clear is ambiguous.
type Twice struct {
	Base
	Also
}

// Named has a field Clear, which hides the promoted method.
type Named struct {
	Clear int
	Base
}
