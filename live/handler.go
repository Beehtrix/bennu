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
	view func(lv Ctx, state any) Component,
	mount func(Ctx) (any, error),
	options []Option,
) (string, http.Handler) {
	page := newLivePage(path, view, mount)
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
		inner, err := render(page, interpreter.NewCtx(r.Context(), path, r.URL, session, false))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		// The token is the session: it names the route to boot and the URL
		// mount saw. No record of this render stays on the server.
		tok, err := app.signer.Sign(sessionToken{Path: path, URL: r.URL.String(), Session: session})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		static, err := app.signer.Sign(staticToken{Path: path})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		body := container(pageID(path), tok, static, inner)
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

// mountPage mounts the page and returns the component for this run.
// Mount runs on the GET, on the join, and on every reconnect, so it
// must be safe to call twice. Use lv.Connected, which returns true if
// the WebSocket connection is open, to tell a dead render from join.
func mountPage(p *livePage, lv Ctx) (Component, error) {
	state, err := p.mount(lv)
	if err != nil {
		return Component{}, fmt.Errorf("mount: %w", err)
	}
	return p.view(lv, state), nil
}

// render mounts the page and renders its markup.
func render(p *livePage, lv Ctx) (string, error) {
	c, err := mountPage(p, lv)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	if err := c.RenderHTML(lv, &b); err != nil {
		return "", fmt.Errorf("render: %w", err)
	}
	return b.String(), nil
}
