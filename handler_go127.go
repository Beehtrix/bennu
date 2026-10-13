// Code generated from BOOK.org by make tangle. DO NOT EDIT.

//go:build go1.27

package bennu

import (
	"net/http"

	"github.com/bilus/bennu/internal/tree"
)

// Handler serves a stateful live page at the route pattern, and returns the
// mux pattern to register it under along with the handler itself:
// mux.Handle(app.Handler(...)). page is the tree function the bennu CLI writes
// for the page's template. The pattern identifies the page in its
// session tokens, so two pages cannot share one. Mount runs on the GET,
// on the join, and on every reconnect, so it must be safe to repeat.
func (app App) Handler[T any](
	pattern string,
	page func(lv Ctx, state *T) (*tree.Tree, error),
	mount func(Ctx) (*T, error),
	options ...Option,
) (string, http.Handler) {
	return newViewHandler(app, pattern,
		func(lv Ctx, state any) (*tree.Tree, error) { return page(lv, state.(*T)) },
		func(lv Ctx) (any, error) { return mount(lv) },
		options)
}
