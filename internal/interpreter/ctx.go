// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import (
	"context"
	"net/url"
	"strconv"
	"strings"

	"github.com/bilus/bennu/internal/target"
)

// Ctx supplies callbacks with the process context and page information
// alongside their state.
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

	// id is the component id, built by WithID.
	id target.ID

	// refs counts the refs of the page's streams.
	refs *int

	// warnings collects Warn calls until the next reset.
	warnings *warnings

	// targets holds the states the last render recorded by component id.
	targets *targets
}

// Connected reports whether a socket is open: false on the dead render, true on
// a join, in event handlers etc. Guard expensive side effects with it in mount.
func (c Ctx) Connected() bool { return c.connected }

// PathValue returns the value the route's {name} wildcard matched, or "".
func (c Ctx) PathValue(name string) string { return c.pathValues[name] }

// Session returns the session value under key, or "" when the session has
// no such key. A page has a session once WithSession registers its read.
func (c Ctx) Session(key string) string { return c.session[key] }

// NewCtx creates a context for a dead render or a connected process.
// A dead render supplies the request URL and session; a connected
// process uses the URL and session from its join message.
func NewCtx(
	ctx context.Context,
	pattern string,
	u *url.URL,
	session map[string]string,
	connected bool,
) Ctx {
	return newCtx(ctx, u, pathValues(pattern, u.Path), session, target.View(), connected)
}

// Connect returns a connected context for lv's request, with tables of its own.
func Connect(lv Ctx) Ctx {
	return newCtx(lv.Context, lv.URL, lv.pathValues, lv.session, lv.id, true)
}

// newCtx creates a context with fresh stream refs, warnings and targets.
func newCtx(
	ctx context.Context,
	u *url.URL,
	pathValues, session map[string]string,
	id target.ID,
	connected bool,
) Ctx {
	return Ctx{
		Context:    ctx,
		URL:        u,
		pathValues: pathValues,
		session:    session,
		connected:  connected,
		id:         id,
		refs:       new(int),
		warnings:   newWarnings(connected),
		targets:    newTargets(connected),
	}
}

// pathValues matches path against a route pattern: names come from the
// pattern's wildcards, values from the path. A {name...} tail takes the
// joined rest, and {$} takes nothing.
func pathValues(pattern, path string) map[string]string {
	values := map[string]string{}
	segs := segments(path)
	for i, part := range segments(pattern) {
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

// segments splits a path or a route pattern at its inner slashes.
func segments(path string) []string {
	return strings.Split(strings.Trim(path, "/"), "/")
}

// WithID returns the Ctx of the nested component with the id.
func (c Ctx) WithID(id string) Ctx {
	c.id = c.id.Plus(target.MustID(id))
	return c
}

// ID returns the component id, the page's own for a Ctx without WithID.
func (c Ctx) ID() target.ID { return c.id }

// WithContext returns a copy of the Ctx over ctx.
func (c Ctx) WithContext(ctx context.Context) Ctx {
	c.Context = ctx
	return c
}

// NextStreamRef returns the next ref of the page's streams, counted from zero.
func (c Ctx) NextStreamRef() string {
	if c.refs == nil {
		return ""
	}
	*c.refs++
	return strconv.Itoa(*c.refs - 1)
}
