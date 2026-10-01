// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"io"
	"net/http"
)

// newPageHandler implements both forms of App.Handler: the generic method
// on Go 1.27 and the reflective method on earlier versions. It registers
// and serves the page at path. The path identifies the view in session
// tokens and supplies the input for its container ID.
func newPageHandler(
	app App,
	path string,
	render func(lv Ctx, state any) Component,
	mount func(Ctx) (any, error),
	options []Option,
) (string, http.Handler) {
	page := newView(path, render, mount)
	for _, opt := range options {
		opt(page)
	}
	app.engine.RegisterView(path, page)
	return "GET " + path, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := page.readSession(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		body, err := app.engine.DeadRender(r.Context(), path, r.URL, session)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		// write errors mean the client left
		_, _ = io.WriteString(w, layout(body))
	})
}
