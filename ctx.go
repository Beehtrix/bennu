// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package bennu

import (
	"context"
	"net/url"

	"github.com/bilus/bennu/internal/interpreter"
	"github.com/bilus/bennu/internal/target"
)

// Ctx is the interpreter's context, containing additional information
// about the live page's process, in addition to the state struct.
type Ctx = interpreter.Ctx

// ComponentID is a component's id, the path WithID builds and Ctx.ID returns.
type ComponentID = target.ID

// NewCtx creates a context for a dead render or a connected process.
func NewCtx(ctx context.Context, pattern string, u *url.URL, session map[string]string, connected bool) Ctx {
	return interpreter.NewCtx(ctx, pattern, u, session, connected)
}
