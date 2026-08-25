// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"context"
	"net/http"
)

// Ctx is what a mount receives.
type Ctx struct {
	context.Context

	// Request dead-rendered the page. On a join it is rebuilt from the URL
	// in the session token, so it has that request's URL and nothing else.
	Request *http.Request

	connected bool
}

// Connected reports whether a socket is open: false on the dead render,
// true on a join. Guard side effects with it.
func (c Ctx) Connected() bool { return c.connected }

// newCtx builds the Ctx for one mount run.
func newCtx(ctx context.Context, r *http.Request, connected bool) Ctx {
	return Ctx{Context: ctx, Request: r, connected: connected}
}
