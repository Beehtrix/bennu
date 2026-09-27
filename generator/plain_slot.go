// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

// plainSlot renders the markup of a plain templ call in the slot.
type plainSlot struct {
	excerpt
	lv string // the template's lv, the context of the render
}

func newPlainSlot(lv string, call excerpt) plainSlot {
	return plainSlot{excerpt: call, lv: lv}
}
