// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import (
	"context"
	"net/url"
	"strings"
)

// Ctx is what a page's callbacks know about the run they serve: the
// context, the page's URL, the route's wildcard values, the session, and
// whether a socket is open. Its parameters are named lv, never ctx, which is a
// context.Context.
type Ctx struct {
	context.Context

	// URL is the page's, as the dead render saw it.
	URL *url.URL

	// pathValues holds the route pattern's wildcards, matched against URL.
	pathValues map[string]string

	// session holds what the WithSession read produced at the dead render.
	session map[string]string

	connected bool
}

// Connected reports whether a socket is open: false on the dead render,
// true on a join. Guard side effects with it.
func (c Ctx) Connected() bool { return c.connected }

// PathValue returns the value the route's {name} wildcard matched, or "".
func (c Ctx) PathValue(name string) string { return c.pathValues[name] }

// Session returns the value the WithSession read stored under key, or "".
func (c Ctx) Session(key string) string { return c.session[key] }

// NewCtx builds the Ctx for one run: the dead render passes its request's
// URL and the session it read, and the interpreter passes the token's.
func NewCtx(ctx context.Context, pattern string, u *url.URL, session map[string]string, connected bool) Ctx {
	return Ctx{
		Context:    ctx,
		URL:        u,
		pathValues: matchPath(pattern, u.Path),
		session:    session,
		connected:  connected,
	}
}

// matchPath matches path against a route pattern: names come from the
// pattern's wildcards, values from the path. A {name...} tail takes the
// joined rest, and {$} takes nothing.
func matchPath(pattern, path string) map[string]string {
	values := map[string]string{}
	segs := strings.Split(strings.Trim(path, "/"), "/")
	for i, part := range strings.Split(strings.Trim(pattern, "/"), "/") {
		if len(part) < 2 || part[0] != '{' || part[len(part)-1] != '}' {
			continue
		}
		name := part[1 : len(part)-1]
		if wild, ok := strings.CutSuffix(name, "..."); ok {
			if i < len(segs) {
				values[wild] = strings.Join(segs[i:], "/")
			}
			return values
		}
		if name != "$" && i < len(segs) {
			values[name] = segs[i]
		}
	}
	return values
}
