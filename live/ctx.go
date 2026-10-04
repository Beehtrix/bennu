// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/target"
)

// Ctx is the interpreter's context, containing additional information
// about the live page's process, in addition to the state struct.
type Ctx = interpreter.Ctx

// ComponentID is a component's id, the path WithID builds and Ctx.ID returns.
type ComponentID = target.ID
