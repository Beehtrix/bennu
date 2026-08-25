// Code generated from BOOK.org by make tangle. DO NOT EDIT.

//go:build go1.27

package live

import (
	"net/http"

	"github.com/bilus/live-templ/component"
)

// Handler serves a stateful live page under the given id. The id names the
// page in its session tokens and roots the ids of everything the page
// renders, so it must be unique within the App and stable across builds.
// Mount runs on the GET, on the join, and on every reconnect, so it must be
// safe to repeat.
func (app App) Handler[T any](
	id string,
	page func(*T) component.Component,
	mount func(Ctx) (*T, error),
	options ...Option,
) http.Handler {
	return newPageHandler(app, id,
		func(state any) component.Component { return page(state.(*T)) },
		func(ctx Ctx) (any, error) { return mount(ctx) },
		options)
}
