// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"fmt"
	"net/http"

	"github.com/bilus/live-templ/interpreter"
)

// pageOptions returns the options of a page's interpreter: in development
// mode, every page but devtools sends its warnings to devtools.
func (app App) pageOptions(path string) []interpreter.Option {
	if app.devtools == nil || path == app.devtools.path {
		return nil
	}
	return []interpreter.Option{interpreter.WithWarningsTo("lv:" + pageID(app.devtools.path))}
}

// pageMonitors returns a page process's monitors: in development mode,
// devtools, for every page but devtools itself.
func (app App) pageMonitors(path string) []string {
	// HOLE(4): devtools' topic, in development mode, for every page but devtools
	return nil
}

// renderDevtools dead-renders the devtools page for the page request r, in a
// live container of its own, which the client joins beside the page's. The
// container stays in the page's bottom right corner.
func (app App) renderDevtools(r *http.Request) (string, error) {
	p := app.devtools
	inner, err := render(p, interpreter.NewCtx(r.Context(), p.path, r.URL, nil, false))
	if err != nil {
		return "", err
	}
	tok, err := app.signer.Sign(sessionToken{Path: p.path, URL: r.URL.String()})
	if err != nil {
		return "", err
	}
	static, err := app.signer.Sign(staticToken{Path: p.path})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`<div id="%s" data-phx-session="%s" data-phx-static="%s" style="position:fixed;right:12px;bottom:12px;z-index:2147483647">%s</div>`,
		pageID(p.path), tok, static, inner), nil
}
