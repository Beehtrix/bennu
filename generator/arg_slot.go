// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"github.com/bilus/live-templ/gosrc"
)

// argSlot renders a handler's argument inside live.Arg for the
// parameter's type, so the compiler checks the type.
type argSlot struct {
	excerpt
	typ gosrc.TypeRef
}

func newArgSlot(f excerpt, typ gosrc.TypeRef) argSlot { return argSlot{excerpt: f, typ: typ} }

func (s argSlot) set(g *liveGenerator, tree string, i int) { setValue(g, tree, i, s) }
