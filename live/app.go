// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package live serves live pages. A group of pages shares one App, and its
// methods return the http.Handlers for a server's mux.
package live

import (
	"embed"
	"io/fs"
	"net/http"
)

// App is shared by a group of live pages.
type App struct {
	trees *registry
}

// NewApp creates an [App].
func NewApp() App {
	return App{trees: newRegistry()}
}

// Assets serves the embedded client bundles. A request for
// /assets/phoenix.min.js returns the pinned phoenix build. The handler is
// served under assets/ already, so use http.StripPrefix.
func (App) Assets() http.Handler {
	sub, err := fs.Sub(assets, "assets")
	if err != nil {
		// the embedded tree always contains assets/
		panic(err)
	}
	return http.FileServer(http.FS(sub))
}

// assets holds the two client bundles, compiled in from live/assets.
//go:embed assets
var assets embed.FS
