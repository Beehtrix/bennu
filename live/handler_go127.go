// Code generated from BOOK.org by make tangle. DO NOT EDIT.

//go:build go1.27

package live

import (
	"net/http"

	"github.com/bilus/live-templ/component"
)

// Handler serves a stateful live page at path, and returns the mux pattern to
// register it under along with the handler itself: mux.Handle(app.Handler(...)).
// The path identifies the page in its session tokens, so two pages cannot share
// one. Mount runs on the GET, on the join, and on every reconnect, so it must be
// safe to repeat.
func (app App) Handler[T any](
	path string,
	page func(*T) component.Component,
	mount func(Ctx) (*T, error),
	options ...Option,
) (string, http.Handler) {
	return newPageHandler(app, path,
		func(state any) component.Component { return page(state.(*T)) },
		func(ctx Ctx) (any, error) { return mount(ctx) },
		options)
}
