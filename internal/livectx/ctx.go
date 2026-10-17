// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package livectx holds the context a view's code receives, lv.
package livectx

import (
	"context"
	"net/url"
	"strconv"
	"strings"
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

	// id is the component id, built by WithID and the path's steps.
	id ID

	// paths holds the text of the ids the current render builds.
	paths *strings.Builder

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

// New creates a context for a dead render or a connected process.
// A dead render supplies the request URL and session; a connected
// process uses the URL and session from its join message.
func New(
	ctx context.Context,
	pattern string,
	u *url.URL,
	session map[string]string,
	connected bool,
) Ctx {
	return newCtx(ctx, u, pathValues(pattern, u.Path), session, PageID(), connected)
}

// Connect returns a connected context for lv's request, with tables of its own.
func Connect(lv Ctx) Ctx {
	return newCtx(lv.Context, lv.URL, lv.pathValues, lv.session, lv.id, true)
}

// newCtx creates a context with fresh stream refs, warnings, targets and paths.
func newCtx(
	ctx context.Context,
	u *url.URL,
	pathValues, session map[string]string,
	id ID,
	connected bool,
) Ctx {
	paths := &strings.Builder{}
	return Ctx{
		Context:    ctx,
		URL:        u,
		pathValues: pathValues,
		session:    session,
		connected:  connected,
		id:         ID{text: id.text, buf: paths},
		paths:      paths,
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

// WithID returns the Ctx of the component at the path, qualified by the escaped id, as in Panel#x.
func (c Ctx) WithID(id string) Ctx {
	c.id = c.id.extend(func(b *strings.Builder) {
		b.WriteByte('#')
		writeEscaped(b, id, stepChars)
	})
	return c
}

// WithField returns the Ctx of the component at the field, a step of the path.
//
//	templ grid(lv bennu.Ctx, s *S) {
//		for _, r := range s.Rows {
//			<div key={ r.ID }>
//				for _, c := range r.Cells {
//					<i key={ c.ID }>@cell(lv, c)</i>
//				}
//			</div>
//		}
//	}
//
// The bennu CLI writes this call for each cell, whose id reads Rows[1].Cells[7]:
//
//	cellTree(lv.WithField("Rows").WithKey(_key1_5).WithField("Cells").WithKey(_key3_7), c)
func (c Ctx) WithField(name string) Ctx {
	dot := !c.id.IsEmpty()
	c.id = c.id.extend(func(b *strings.Builder) {
		if dot {
			b.WriteByte('.')
		}
		writeEscaped(b, name, stepChars)
	})
	return c
}

// WithCall returns the Ctx of the component at the method's result, a step of the path.
//
//	templ visible(lv bennu.Ctx, s *S) {
//		for _, c := range s.Visible() {
//			<i key={ c.ID }>@cell(lv, c)</i>
//		}
//	}
//
// The bennu CLI writes this call for each cell, whose id reads Visible()[3]:
//
//	cellTree(lv.WithCall("Visible").WithKey(_key1_5), c)
func (c Ctx) WithCall(name string) Ctx {
	dot := !c.id.IsEmpty()
	c.id = c.id.extend(func(b *strings.Builder) {
		if dot {
			b.WriteByte('.')
		}
		writeEscaped(b, name, stepChars)
		b.WriteString("()")
	})
	return c
}

// WithKey returns the Ctx of the component at the element with the key, a step of the path.
//
//	templ list(lv bennu.Ctx, l *L) {
//		for _, c := range *l {
//			<i key={ c.ID }>@cell(lv, c)</i>
//		}
//	}
//
// The keys transform declares the key, and the first key's id reads .[3]:
//
//	_key1_5 := c.ID
//	cellTree(lv.WithKey(_key1_5), c)
func (c Ctx) WithKey(key any) Ctx {
	first := c.id.IsEmpty()
	c.id = c.id.extend(func(b *strings.Builder) {
		if first {
			b.WriteByte('.')
		}
		b.WriteByte('[')
		writeKey(b, key)
		b.WriteByte(']')
	})
	return c
}

// Within returns lv as the Ctx of the component at id.
func Within(lv Ctx, id ID) Ctx {
	lv.id = id
	return lv
}

// resetPaths starts a new array for the ids of the next render.
func (c Ctx) resetPaths() {
	if c.paths != nil {
		c.paths.Reset()
	}
}

// ID returns the component id, the page's own for a Ctx without WithID.
func (c Ctx) ID() ID { return c.id }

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
