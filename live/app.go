// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package live serves live pages. A group of pages shares one App, and its
// methods return the http.Handlers for a server's mux.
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
}

// NewApp creates an [App].
func NewApp() App {
	secret := make([]byte, 32)
	// crypto/rand.Read is documented never to fail.
	_, _ = rand.Read(secret)
	return App{signer: token.Signer{Secret: secret, MaxAge: sessionMaxAge}, engine: engine.New()}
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
