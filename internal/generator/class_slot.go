// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

// classSlot sets a class attribute's value and its style slot from one evaluation.
type classSlot struct {
	excerpt
	lv    string // the template's lv, the context of the render
	style int    // the index of the element's style slot
}

func newClassSlot(lv string, f excerpt, style int) classSlot {
	return classSlot{excerpt: f, lv: lv, style: style}
}
