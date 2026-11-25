// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package bennu

import (
	"io"
	"log"
	"net/http"

	"github.com/bilus/bennu/internal/tree"
)

// newViewHandler implements both forms of App.Handler: the generic method
// on Go 1.27 and the reflective method on earlier versions. It registers
// the view under name for later joins and serves its first request at the
// mux pattern GET name. The name identifies the view in session tokens and
// supplies the input for its container ID.
func newViewHandler(
	app App,
	name string,
	render func(lv Ctx, state any) (*tree.Tree, error),
	mount func(Ctx) (any, error),
	options []Option,
) (string, http.Handler) {
	view := newView(name, render, mount)
	for _, opt := range options {
		opt(view)
	}
	app.engine.RegisterView(name, view)
	return "GET " + name, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := view.readSession(r)
		if err != nil {
			log.Printf("live: session of %s: %v", name, err)
			internalError(w)
			return
		}
		body, err := app.engine.DeadRender(r.Context(), name, r.URL, session)
		if err != nil && body == "" {
			internalError(w)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err != nil {
			// Devtools shows the crash in this development response.
			w.WriteHeader(http.StatusInternalServerError)
		}
		// write errors mean the client left
		_, _ = io.WriteString(w, layout(body, app.assetsPath, app.socketPath))
	})
}

// internalError serves the status 500 reason phrase as HTML, hiding the error text.
func internalError(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusInternalServerError)
	// write errors mean the client left
	_, _ = io.WriteString(w, http.StatusText(http.StatusInternalServerError))
}
