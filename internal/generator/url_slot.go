// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

// urlSlot renders a URL attribute's value through templ's sanitizer.
type urlSlot struct{ excerpt }

func newURLSlot(f excerpt) urlSlot { return urlSlot{f} }

func (s urlSlot) set(g *liveGenerator, tree string, i int) { setValue(g, tree, i, s) }
