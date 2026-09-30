// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"fmt"
	"io"
	"net/http"

	"github.com/bilus/live-templ/engine"
	"github.com/bilus/live-templ/interpreter"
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
		inner, err := deadRender(page, interpreter.NewCtx(r.Context(), path, r.URL, session, false))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		body, err := app.containerOf(page, " data-phx-main", r.URL.String(), session, inner)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if app.devtools != nil {
			devtools, err := app.renderDevtools(r)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			body = devtools + body
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		// write errors mean the client left
		_, _ = io.WriteString(w, layout(body))
	})
}

// containerOf wraps rendered markup with a view ID and signed tokens.
// The client returns these tokens when joining. The session token holds
// the view name, mount URL and session map, so this function leaves no
// record of the render on the server.
func (app App) containerOf(v *view, attrs, url string, session map[string]string, inner string) (string, error) {
	tok, static, err := app.engine.SignView(v.name, url, session)
	if err != nil {
		return "", err
	}
	return container(engine.ViewID(v.name), attrs, tok, static, inner), nil
}

// deadRender mounts a view and returns HTML assembled from its render tree.
// It uses the same tree function as the join.
func deadRender(v *view, lv Ctx) (string, error) {
	state, err := v.Mount(lv)
	if err != nil {
		return "", err
	}
	t, err := v.Render(lv, state)
	if err != nil {
		return "", fmt.Errorf("render: %w", err)
	}
	return string(t.MarshalHTML()), nil
}
