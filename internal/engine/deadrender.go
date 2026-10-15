// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package engine

import (
	"context"
	"fmt"
	"log"
	"net/url"

	"github.com/bilus/bennu/internal/effect"
	"github.com/bilus/bennu/internal/interpreter"
	"github.com/bilus/bennu/internal/livectx"
)

// DeadRender returns the initial body for the registered view name.
// On success, it signs the main container and prepends devtools in development mode.
// A view crash returns an error and, if devtools can show it, a body.
// That body contains only devtools, preventing a join of the crashed view.
func (e *Engine) DeadRender(ctx context.Context, name string, pageURL *url.URL, session map[string]string) (string, error) {
	v, ok := e.view(name)
	if !ok {
		return "", e.failed(name, fmt.Errorf("unknown view %q", name))
	}
	inner, crash := interpreter.DeadRender(v, livectx.New(ctx, name, pageURL, session, false))
	devtools, err := e.renderDevtools(ctx, pageURL, crash)
	if err != nil {
		return "", e.failed(name, err)
	}
	if crash != nil {
		return devtools, fmt.Errorf("dead render of %s crashed: %s", name, crash.Message)
	}
	body, err := e.containerOf(name, " data-phx-main", pageURL.String(), session, inner)
	if err != nil {
		return "", e.failed(name, err)
	}
	return devtools + body, nil
}

// failed logs and returns unknown-view, signing and devtools failures.
func (e *Engine) failed(name string, err error) error {
	log.Printf("engine: dead render of %s: %v", name, err)
	return err
}

// view looks up the view registered under name.
func (e *Engine) view(name string) (interpreter.View, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	v, ok := e.views[name]
	return v, ok
}

// containerOf wraps inner with the view's ID, attrs and signed tokens.
// signView supplies both tokens for the client to return on join.
// The session token holds the name, mount URL and session map, so the
// server needs no record of the render.
func (e *Engine) containerOf(name, attrs, url string, session map[string]string, inner string) (string, error) {
	tok, static, err := e.signView(name, url, session)
	if err != nil {
		return "", err
	}
	return container(viewID(name), attrs, tok, static, inner), nil
}

// container encloses a view's markup in a div with its ID and tokens.
// It inserts attrs immediately after the ID attribute, allowing callers
// to mark the main page with data-phx-main.
func container(id, attrs, session, static, inner string) string {
	return fmt.Sprintf(
		`<div id="%s"%s data-phx-session="%s" data-phx-static="%s">%s</div>`,
		id, attrs, session, static, inner)
}

// renderDevtools returns an empty string outside development mode.
// Otherwise it renders a disconnected view at pageURL, putting any page
// crash in the session for both dead render and join. The returned container
// joins separately and uses inline styles to stay at the bottom right.
// If devtools' dead render fails, it returns an error and no container.
func (e *Engine) renderDevtools(ctx context.Context, pageURL *url.URL, crash *effect.CrashReport) (string, error) {
	name := e.devtoolsName()
	if name == "" {
		return "", nil
	}
	v, ok := e.view(name)
	if !ok {
		return "", fmt.Errorf("unknown view %q", name)
	}
	var session map[string]string
	if crash != nil {
		session = livectx.CrashSession(*crash)
	}
	inner, report := interpreter.DeadRender(v, livectx.New(ctx, name, pageURL, session, false))
	if report != nil {
		return "", fmt.Errorf("devtools crashed: %s", report.Message)
	}
	return e.containerOf(name, ` style="position:fixed;right:12px;bottom:12px;z-index:2147483647"`, pageURL.String(), session, inner)
}

// devtoolsName returns devtools' view name, or "" outside development mode.
func (e *Engine) devtoolsName() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.devtools
}
