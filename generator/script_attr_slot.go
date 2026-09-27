// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

// scriptAttrSlot holds a script attribute's dynamic for the element's scripts slot.
type scriptAttrSlot struct{ excerpt }

func newScriptAttrSlot(f excerpt) scriptAttrSlot { return scriptAttrSlot{f} }

// set writes nothing: the element's scripts slot sets this dynamic.
func (s scriptAttrSlot) set(*liveGenerator, string, int) {}
