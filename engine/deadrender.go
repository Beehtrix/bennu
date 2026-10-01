// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package engine

import (
	"context"
	"fmt"
	"net/url"

	"github.com/bilus/live-templ/interpreter"
)

// DeadRender returns the first response's body for the registered name.
// It mounts and renders a disconnected view, signs its main container,
// and prefixes devtools' container in development mode.
func (e *Engine) DeadRender(ctx context.Context, name string, pageURL *url.URL, session map[string]string) (string, error) {
	v, ok := e.view(name)
	if !ok {
		return "", fmt.Errorf("unknown view %q", name)
	}
	inner, err := deadRender(v, interpreter.NewCtx(ctx, name, pageURL, session, false))
	if err != nil {
		return "", err
	}
	body, err := e.containerOf(name, " data-phx-main", pageURL.String(), session, inner)
	if err != nil {
		return "", err
	}
	devtools, err := e.renderDevtools(ctx, pageURL)
	if err != nil {
		return "", err
	}
	return devtools + body, nil
}

// view looks up the view registered under name.
func (e *Engine) view(name string) (interpreter.View, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	v, ok := e.views[name]
	return v, ok
}

// deadRender calls Mount and Render with lv, then returns the tree's HTML.
// The dead render and the join use the same tree function.
func deadRender(v interpreter.View, lv interpreter.Ctx) (string, error) {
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

// containerOf wraps inner with the view's ID, attrs and signed tokens.
// SignView supplies both tokens for the client to return on join.
// The session token holds the name, mount URL and session map, so the
// server needs no record of the render.
func (e *Engine) containerOf(name, attrs, url string, session map[string]string, inner string) (string, error) {
	tok, static, err := e.SignView(name, url, session)
	if err != nil {
		return "", err
	}
	return container(ViewID(name), attrs, tok, static, inner), nil
}

// container encloses a view's markup in a div with its ID and tokens.
// It inserts attrs immediately after the ID attribute, allowing callers
// to mark the main page with data-phx-main.
func container(id, attrs, session, static, inner string) string {
	return fmt.Sprintf(
		`<div id="%s"%s data-phx-session="%s" data-phx-static="%s">%s</div>`,
		id, attrs, session, static, inner)
}

// renderDevtools returns devtools' container, or nothing outside development
// mode. It renders a disconnected view at pageURL with no session. The
// client joins this container separately. Inline styles fix its position
// at the bottom right of the viewport.
func (e *Engine) renderDevtools(ctx context.Context, pageURL *url.URL) (string, error) {
	name := e.devtoolsName()
	if name == "" {
		return "", nil
	}
	v, ok := e.view(name)
	if !ok {
		return "", fmt.Errorf("unknown view %q", name)
	}
	inner, err := deadRender(v, interpreter.NewCtx(ctx, name, pageURL, nil, false))
	if err != nil {
		return "", err
	}
	return e.containerOf(name, ` style="position:fixed;right:12px;bottom:12px;z-index:2147483647"`, pageURL.String(), nil, inner)
}

// devtoolsName returns devtools' view name, or "" outside development mode.
func (e *Engine) devtoolsName() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.devtools
}
