// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

// boolAttrSlot renders a boolean attribute, present when its expression
// holds.
type boolAttrSlot struct {
	excerpt
	name string
}

func newBoolAttrSlot(f excerpt, name string) boolAttrSlot {
	return boolAttrSlot{excerpt: f, name: name}
}

func (s boolAttrSlot) set(g *liveGenerator, tree string, i int) { setValue(g, tree, i, s) }
