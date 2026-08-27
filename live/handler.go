// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/bilus/live-templ/component"
)

// newPageHandler is the actual handler implementation shared by the generic
// (go1.27) and reflective (earlier) forms of App.Handler. The path identifies
// the page in its session tokens, and its hash roots the ids it renders.
func newPageHandler(
	app App,
	path string,
	pageFn func(any) component.Component,
	mount func(Ctx) (any, error),
	options []Option,
) (string, http.Handler) {
	page := &livePage{mount: mount, pageFn: pageFn}
	app.routes.add(path, page)
	return "GET " + path, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inner, err := render(page, newCtx(r.Context(), r, false))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		// The token is the session: it names the route to boot and the URL
		// mount saw. No record of this render stays on the server.
		session := signSession(app.secret, sessionClaims{Path: path, URL: r.URL.String()})
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		// write errors mean the client left
		_, _ = io.WriteString(w, layout(container(pageID(path), session, inner)))
	})
}

// render mounts the page and renders its markup.
func render(p *livePage, ctx Ctx) (string, error) {
	state, err := p.mount(ctx)
	if err != nil {
		return "", fmt.Errorf("mount: %w", err)
	}
	var b strings.Builder
	if err := p.pageFn(state).Render(ctx, &b); err != nil {
		return "", fmt.Errorf("render: %w", err)
	}
	return b.String(), nil
}
