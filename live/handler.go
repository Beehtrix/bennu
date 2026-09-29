// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/bilus/live-templ/interpreter"
)

// newPageHandler is the actual handler implementation shared by the
// generic (go1.27) and reflective (earlier) forms of App.Handler. The
// path identifies the page in its session tokens, and its hash roots
// the ids it renders.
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
	app.engine.Register(path, page)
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

// containerOf wraps a view's dead-rendered markup in the view's container,
// with the tokens the client sends back at the join. The session token is
// the session: it names the view to boot and the URL mount saw, and no
// record of this render stays on the server.
func (app App) containerOf(v *view, attrs, url string, session map[string]string, inner string) (string, error) {
	tok, err := app.signer.Sign(sessionToken{View: v.name, URL: url, Session: session})
	if err != nil {
		return "", err
	}
	static, err := app.signer.Sign(staticToken{View: v.name})
	if err != nil {
		return "", err
	}
	return container(viewID(v.name), attrs, tok, static, inner), nil
}

// mountPage mounts the page and returns the component for this run.
// Mount runs on the GET, on the join, and on every reconnect, so it
// must be safe to call twice. Use lv.Connected, which returns true if
// the WebSocket connection is open, to tell a dead render from join.
func mountPage(v *view, lv Ctx) (Component, error) {
	state, err := v.mount(lv)
	if err != nil {
		return Component{}, fmt.Errorf("mount: %w", err)
	}
	return v.render(lv, state), nil
}

// deadRender mounts the view and renders its markup for the dead render.
func deadRender(v *view, lv Ctx) (string, error) {
	c, err := mountPage(v, lv)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	if err := c.RenderHTML(lv, &b); err != nil {
		return "", fmt.Errorf("render: %w", err)
	}
	return b.String(), nil
}
