// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// Ctx is what a page's callbacks know about the live page's process, in
// addition to its state struct.
type Ctx struct {
	context.Context

	// URL is the page's original URL from the dead render.
	URL *url.URL

	// pathValues holds the route pattern's wildcards, coming from
	// http.Request.PathValue.
	pathValues map[string]string

	// session holds the session values by key.
	session map[string]string

	connected bool

	// id is the instance's ids from WithID, joined by slashes.
	id string
}

// Connected reports whether a socket is open: false on the dead render, true on
// a join, in event handlers etc. Guard expensive side effects with it in mount.
func (c Ctx) Connected() bool { return c.connected }

// PathValue returns the value the route's {name} wildcard matched, or "".
func (c Ctx) PathValue(name string) string { return c.pathValues[name] }

// Session returns the session value under key, or "" when the session has
// no such key. A page has a session once WithSession registers its read.
func (c Ctx) Session(key string) string { return c.session[key] }

// NewCtx builds the Ctx for a live page's process, or for the dead render:
// the dead render passes its request's URL and the session it read, and the
// interpreter passes the same URL it gets through the join message.
func NewCtx(
	ctx context.Context,
	pattern string,
	u *url.URL,
	session map[string]string,
	connected bool,
) Ctx {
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

// WithID is the ctx of a nested instance, with id behind the receiver's.
func (c Ctx) WithID(id string) Ctx {
	if strings.ContainsAny(id, "/:") {
		panic(fmt.Sprintf("live: WithID(%q): an id cannot contain a slash or a colon", id))
	}
	if c.id != "" {
		id = c.id + "/" + id
	}
	c.id = id
	return c
}

// ID is the instance's place on the page, empty for the page itself.
func (c Ctx) ID() string { return c.id }
