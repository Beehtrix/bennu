// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package engine

import (
	"context"
	"fmt"
	"log"
	"net/url"

	"github.com/bilus/live-templ/interpreter"
)

// DeadRender returns the first response's body for the registered name.
// It signs the disconnected view's main container and prefixes devtools in development mode.
// A view crash returns an error, with a body only when devtools can show the crash.
func (e *Engine) DeadRender(ctx context.Context, name string, pageURL *url.URL, session map[string]string) (string, error) {
	v, ok := e.view(name)
	if !ok {
		return "", e.failed(name, fmt.Errorf("unknown view %q", name))
	}
	inner, crash := interpreter.DeadRender(v, interpreter.NewCtx(ctx, name, pageURL, session, false))
	devtools, err := e.renderDevtools(ctx, name, pageURL, crash)
	if err != nil {
		return "", e.failed(name, err)
	}
	var crashed error
	if crash != nil {
		crashed = fmt.Errorf("dead render of %s crashed: %s", name, crash.Message)
		if devtools == "" {
			return "", crashed
		}
	}
	body, err := e.containerOf(name, " data-phx-main", pageURL.String(), session, inner)
	if err != nil {
		return "", e.failed(name, err)
	}
	return devtools + body, crashed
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
// mode. It renders a disconnected view at pageURL without a session,
// delivering any page crash first. The client joins this container
// separately. Inline styles fix it at the bottom right. A failure in
// devtools' dead render returns an error without a container.
func (e *Engine) renderDevtools(ctx context.Context, page string, pageURL *url.URL, crash *interpreter.CrashReport) (string, error) {
	name := e.devtoolsName()
	if name == "" {
		return "", nil
	}
	v, ok := e.view(name)
	if !ok {
		return "", fmt.Errorf("unknown view %q", name)
	}
	var events []interpreter.ServerEvent
	if crash != nil {
		events = append(events, interpreter.NewServerEvent("lv:"+ViewID(page), interpreter.NewDown(crash)))
	}
	inner, report := interpreter.DeadRender(v, interpreter.NewCtx(ctx, name, pageURL, nil, false), events...)
	if report != nil {
		return "", fmt.Errorf("devtools crashed: %s", report.Message)
	}
	return e.containerOf(name, ` style="position:fixed;right:12px;bottom:12px;z-index:2147483647"`, pageURL.String(), nil, inner)
}

// devtoolsName returns devtools' view name, or "" outside development mode.
func (e *Engine) devtoolsName() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.devtools
}
