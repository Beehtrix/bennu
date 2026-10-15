// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

// handlerSlot renders a handler's event name, with its method inside
// livegen.Method, so the compiler checks the method's signature.
type handlerSlot struct{ call *handlerCall }

func newHandlerSlot(call *handlerCall) handlerSlot { return handlerSlot{call: call} }

// source is the method value, at the handler expression's place.
func (s handlerSlot) source() excerpt { return s.call.method }

// set writes the event name's statement.
//
//	<button phx-click={ c.Set(345) }>set</button>    Set(lv bennu.Ctx, n int)
//	root_qd2.Set(0, livegen.Text(livegen.On(lv, "C:Set", livegen.Method[func(bennu.Ctx, int)](c.Set))))
//	                                        ^^  ^^^^^^^                 ^^^^^^^^^^^^^^^^^^^^  ^^^^^
//	                                        lv  key                     sig                   the method, between its line directives
func (s handlerSlot) set(g *liveGenerator, tree string, i int) { setValue(g, tree, i, s) }
