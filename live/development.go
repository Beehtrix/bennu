// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"net/http"

	"github.com/bilus/live-templ/interpreter"
)

// viewOptions returns the options of a view's interpreter: in development
// mode, every view but devtools sends its warnings to devtools.
func (app App) viewOptions(name string) []interpreter.Option {
	if app.devtools == nil || name == app.devtools.name {
		return nil
	}
	return []interpreter.Option{interpreter.WithWarningsTo("lv:" + viewID(app.devtools.name))}
}

// viewMonitors returns a view process's monitors: in development mode,
// devtools, for every view but devtools itself.
func (app App) viewMonitors(name string) []string {
	// HOLE(5): devtools' topic, in development mode, for every page but devtools
	return nil
}

// renderDevtools dead-renders the devtools view for the page request r, in a
// container of its own, which the client joins beside the page's. The
// container stays in the page's bottom right corner.
func (app App) renderDevtools(r *http.Request) (string, error) {
	v := app.devtools
	inner, err := deadRender(v, interpreter.NewCtx(r.Context(), v.name, r.URL, nil, false))
	if err != nil {
		return "", err
	}
	return app.containerOf(v, ` style="position:fixed;right:12px;bottom:12px;z-index:2147483647"`, r.URL.String(), nil, inner)
}
