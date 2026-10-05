// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

// scriptsSlot sets an element's script items and script attributes from one evaluation each.
type scriptsSlot struct {
	excerpt
	lv    string       // the template's lv, the context of the render
	calls []scriptCall // the element's script attributes, in order
}

func newScriptsSlot(lv string, first excerpt, calls []scriptCall) scriptsSlot {
	return scriptsSlot{excerpt: first, lv: lv, calls: calls}
}

// scriptCall is a script attribute's expression and the index of its slot.
type scriptCall struct {
	excerpt
	at int // the index of the attribute's slot
}

func newScriptCall(f excerpt, at int) scriptCall { return scriptCall{excerpt: f, at: at} }
