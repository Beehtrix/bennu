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

// set writes the boolean attribute's statement, a livegen.If on the condition.
//
//	<input type="checkbox" name="agree" checked?={ s.Profile.Agree }/>
//	                                    ^^^^^^^    ^^^^^^^^^^^^^^^
//	                                    name       the excerpt
//	t_qd1.Set(7, livegen.If(s.Profile.Agree, " checked"))
//	^^^^^     ^          ^^^^^^^^^^^^^^^  ^^^^^^^^^^
//	tree      i          the excerpt      " " + name
func (s boolAttrSlot) set(g *liveGenerator, tree string, i int) { setValue(g, tree, i, s) }
