// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package live serves live pages. A group of pages shares one App, and
// its methods return the http.Handlers for a server's mux.
package live

import (
	"crypto/rand"
	"embed"
	"io/fs"
	"net/http"

	"github.com/bilus/live-templ/engine"
	"github.com/bilus/live-templ/token"
)

// App holds the shared configuration and view registry for live pages.
type App struct {
	//
	// TODO(bilus): persist the signing secret. NewApp generates a fresh secret,
	// so a restart invalidates open tabs' tokens. Two applications with
	// different secrets cannot verify each other's tokens.
	engine   *engine.Engine // runs views and signs and verifies view tokens
	devtools *view          // development view; nil outside development mode
}

// NewApp creates an [App] and applies opts.
func NewApp(opts ...AppOption) App {
	secret := make([]byte, 32)
	// crypto/rand.Read is documented never to fail.
	_, _ = rand.Read(secret)
	var o appOptions
	for _, opt := range opts {
		opt(&o)
	}
	app := App{
		engine:   engine.New(token.Signer{Secret: secret, MaxAge: sessionMaxAge}),
		devtools: o.devtools,
	}
	if app.devtools != nil {
		app.engine.RegisterDevTools(app.devtools.name, app.devtools)
	}
	return app
}

// appOptions collects settings before NewApp constructs the application.
type appOptions struct{ devtools *view }

// AppOption applies an application setting.
type AppOption func(*appOptions)

// devtoolsName identifies the devtools view in signed tokens.
const devtoolsName = "devtools"

// WithDevTools installs a development view alongside every page.
// Page processes forward their warnings to this view.
func WithDevTools[T any](render func(lv Ctx, state *T) Component, mount func(Ctx) (*T, error)) AppOption {
	return func(o *appOptions) {
		o.devtools = newView(devtoolsName,
			func(lv Ctx, state any) Component { return render(lv, state.(*T)) },
			func(lv Ctx) (any, error) { return mount(lv) })
	}
}

// Assets serves the embedded client bundles and the pattern to mount
// them under: mux.Handle(app.Assets()). A request for
// /assets/phoenix.min.js returns the pinned phoenix build.
func (App) Assets() (string, http.Handler) {
	sub, err := fs.Sub(assets, "assets")
	if err != nil {
		// the embedded tree always contains assets/
		panic(err)
	}
	return "GET /assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(sub)))
}

// assets holds the two client bundles, compiled in from live/assets.
//go:embed assets
var assets embed.FS
