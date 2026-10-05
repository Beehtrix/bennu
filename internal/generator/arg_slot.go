// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"github.com/bilus/bennu/internal/gosrc"
)

// argSlot renders a handler's argument inside livegen.Arg for the
// parameter's type, so the compiler checks the type.
type argSlot struct {
	excerpt
	typ gosrc.TypeRef
}

func newArgSlot(f excerpt, typ gosrc.TypeRef) argSlot { return argSlot{excerpt: f, typ: typ} }

// set writes the argument's statement, with the parameter's type in livegen.Arg.
//
//	<button class="pick" phx-click={ c.Pick } phx-value-item={ item }>pick</button>    Pick(lv bennu.Ctx, item string)
//	                                                           ^^^^
//	                                                           the excerpt
//	root_qd15.Set(2, livegen.Text(livegen.Arg[string](item)))
//	^^^^^^^^^     ^                     ^^^^^^  ^^^^
//	tree          i                     typ     the excerpt, between its line directives
func (s argSlot) set(g *liveGenerator, tree string, i int) { setValue(g, tree, i, s) }
