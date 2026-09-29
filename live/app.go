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

// App is shared by a group of live pages.
type App struct {
	//
	// TODO(bilus): persist it. A secret generated per App dies with the
	// process, so a restart invalidates every token in every open tab, and
	// two machines behind a load balancer reject each other's tokens.
	signer token.Signer // signs and verifies the session and static tokens
	engine *engine.Engine
	devtools *livePage // the devtools page in development mode, or nil
}

// NewApp creates an [App] with the options.
func NewApp(opts ...AppOption) App {
	secret := make([]byte, 32)
	// crypto/rand.Read is documented never to fail.
	_, _ = rand.Read(secret)
	var o appOptions
	for _, opt := range opts {
		opt(&o)
	}
	app := App{
		signer:   token.Signer{Secret: secret, MaxAge: sessionMaxAge},
		engine:   engine.New(),
		devtools: o.devtools,
	}
	if app.devtools != nil {
		app.engine.Register(app.devtools.path, app.devtools)
	}
	return app
}

// appOptions holds the settings of NewApp's options.
type appOptions struct{ devtools *livePage }

// AppOption configures an App.
type AppOption func(*appOptions)

// devtoolsPath identifies the devtools page in its session tokens.
const devtoolsPath = "/live-templ/devtools"

// WithDevTools turns on development mode with a devtools page: the dead
// render puts it beside every page, and every page sends it its warnings.
func WithDevTools[T any](view func(lv Ctx, state *T) Component, mount func(Ctx) (*T, error)) AppOption {
	return func(o *appOptions) {
		o.devtools = newLivePage(devtoolsPath,
			func(lv Ctx, state any) Component { return view(lv, state.(*T)) },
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
