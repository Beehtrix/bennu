// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package bennu serves live pages. A group of pages shares one App, and
// its methods return the http.Handlers for a server's mux.
package bennu

import (
	"bytes"
	"crypto/rand"
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"strings"

	"github.com/bilus/bennu/internal/engine"
	"github.com/bilus/bennu/internal/tree"
)

// App holds the shared configuration and view registry for live pages.
type App struct {
	engine     *engine.Engine // runs views and signs and verifies view tokens
	devtools   *view          // development view; nil outside development mode
	assetsPath string         // where Assets serves the client bundles, as the pages name it
	socketPath string         // the socket's address, as the pages give it to the client
}

// NewApp creates an [App] and applies opts.
func NewApp(opts ...AppOption) App {
	o := appOptions{assetsPath: "/assets", socketPath: "/live"}
	for _, opt := range opts {
		opt(&o)
	}
	if o.secret == nil {
		// Without WithSessionSecret the tokens last as long as this App.
		o.secret = make([]byte, minSecretLen)
		// crypto/rand.Read is documented never to fail.
		_, _ = rand.Read(o.secret)
	}
	app := App{
		engine:     engine.New(o.secret, sessionMaxAge),
		devtools:   o.devtools,
		assetsPath: o.assetsPath,
		socketPath: o.socketPath,
	}
	if app.devtools != nil {
		app.engine.RegisterDevTools(app.devtools.name, app.devtools)
	}
	return app
}

// appOptions collects settings before NewApp constructs the application.
type appOptions struct {
	devtools   *view
	secret     []byte // nil without WithSessionSecret
	assetsPath string
	socketPath string
}

// minSecretLen is the output size of HMAC-SHA256, which signs the tokens.
const minSecretLen = 32

// AppOption applies an application setting.
type AppOption func(*appOptions)

// devtoolsName identifies the devtools view in signed tokens.
const devtoolsName = "devtools"

// WithDevTools installs a development view alongside every page.
// Page processes forward their warnings to this view.
func WithDevTools[T any](render func(lv Ctx, state *T) (*tree.Tree, error), mount func(Ctx) (*T, error)) AppOption {
	return func(o *appOptions) {
		o.devtools = newView(devtoolsName,
			func(lv Ctx, state any) (*tree.Tree, error) { return render(lv, state.(*T)) },
			func(lv Ctx) (any, error) { return mount(lv) })
	}
}

// WithSessionSecret sets the secret that signs session tokens. It panics under 32 bytes.
func WithSessionSecret(secret []byte) AppOption {
	if len(secret) < minSecretLen {
		panic(fmt.Sprintf("bennu: session secret has %d bytes, need at least %d", len(secret), minSecretLen))
	}
	secret = bytes.Clone(secret)
	return func(o *appOptions) { o.secret = secret }
}

// WithAssetsPath sets the path of the client bundles. It panics for a malformed path.
func WithAssetsPath(path string) AppOption {
	mustBeMountPath("assets", path)
	return func(o *appOptions) { o.assetsPath = path }
}

// WithSocketPath sets the path of the pages' socket. It panics for a malformed path.
func WithSocketPath(path string) AppOption {
	mustBeMountPath("socket", path)
	return func(o *appOptions) { o.socketPath = path }
}

// Assets serves the embedded client bundles and the pattern to mount
// them under: mux.Handle(app.Assets()). A request for
// /assets/phoenix.min.js returns the pinned phoenix build, or for the
// same file under the path of WithAssetsPath.
func (app App) Assets() (string, http.Handler) {
	sub, err := fs.Sub(assets, "assets")
	if err != nil {
		// the embedded tree always contains assets/
		panic(err)
	}
	prefix := app.assetsPath + "/"
	return "GET " + prefix, http.StripPrefix(prefix, http.FileServer(http.FS(sub)))
}

// mustBeMountPath panics unless the path starts with a slash and does not
// end with one, so a pattern and an address can both be built from it.
func mustBeMountPath(setting, path string) {
	if !strings.HasPrefix(path, "/") || strings.HasSuffix(path, "/") {
		panic(fmt.Sprintf("bennu: %s path %q must start with a slash and not end with one", setting, path))
	}
}

// assets holds the two client bundles, compiled in from assets.
//go:embed assets
var assets embed.FS
