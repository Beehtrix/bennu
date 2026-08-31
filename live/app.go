// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package live serves live pages. A group of pages shares one App, and its
// methods return the http.Handlers for a server's mux.
package live

import (
	"crypto/rand"
	"embed"
	"io/fs"
	"net/http"

	"github.com/bilus/live-templ/live/backend/native"
)

// App is shared by a group of live pages.
type App struct {
	// secret signs session tokens.
	//
	// TODO(bilus): persist it. A secret generated per App dies with the
	// process, so a restart invalidates every token in every open tab, and
	// two machines behind a load balancer reject each other's tokens.
	secret []byte
	routes *routes
	// backend runs a process per joined page.
	backend *native.Backend
}

// NewApp creates an [App].
func NewApp() App {
	secret := make([]byte, 32)
	// crypto/rand.Read is documented never to fail.
	_, _ = rand.Read(secret)
	app := App{secret: secret, routes: newRoutes()}
	app.backend = native.New(app.boot)
	return app
}

// Assets serves the embedded client bundles and the pattern to mount them
// under: mux.Handle(app.Assets()). A request for /assets/phoenix.min.js
// returns the pinned phoenix build.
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
