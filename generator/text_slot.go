// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

// textSlot renders an expression as text.
type textSlot struct{ excerpt }

func newTextSlot(f excerpt) textSlot { return textSlot{f} }

func (s textSlot) set(g *liveGenerator, tree string, i int) { setValue(g, tree, i, s) }
