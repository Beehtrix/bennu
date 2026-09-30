// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"net/http"

	"github.com/bilus/live-templ/interpreter"
)

// viewOptions configures warning delivery to devtools in development mode.
// The devtools view itself receives no forwarding option.
func (app App) viewOptions(name string) []interpreter.Option {
	if app.devtools == nil || name == app.devtools.name {
		return nil
	}
	return []interpreter.Option{interpreter.WithWarningsTo("lv:" + viewID(app.devtools.name))}
}

// viewMonitors returns the devtools topic as a monitor in development mode.
// It returns no monitors for devtools itself or when development is off.
func (app App) viewMonitors(name string) []string {
	if app.devtools == nil || name == app.devtools.name {
		return nil
	}
	return []string{"lv:" + viewID(app.devtools.name)}
}

// renderDevtools renders the development view for r in its own container.
// The client joins that container separately from the main page.
// Inline styles fix it to the bottom right of the viewport.
func (app App) renderDevtools(r *http.Request) (string, error) {
	v := app.devtools
	inner, err := deadRender(v, interpreter.NewCtx(r.Context(), v.name, r.URL, nil, false))
	if err != nil {
		return "", err
	}
	return app.containerOf(v, ` style="position:fixed;right:12px;bottom:12px;z-index:2147483647"`, r.URL.String(), nil, inner)
}
