// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"io"
	"net/http"
	"strings"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/tree"
)

// newPageHandler is the actual handler implementation shared by the generic
// (go1.27) and reflective (earlier) forms of App.Handler.
func newPageHandler(
	app App,
	pageFn func(any) component.Component,
	mount func(Ctx) (any, error),
	options []Option,
) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		state, err := mount(Ctx{})
		if err != nil {
			http.Error(w, "mount: "+err.Error(), http.StatusInternalServerError)
			return
		}
		var inner strings.Builder
		if err := pageFn(state).Render(r.Context(), &inner); err != nil {
			http.Error(w, "render: "+err.Error(), http.StatusInternalServerError)
			return
		}
		id := "phx-" + token()
		app.trees.put(id, tree.New([]string{inner.String()}))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		// write errors mean the client left
		_, _ = io.WriteString(w, layout(container(id, inner.String())))
	})
}
