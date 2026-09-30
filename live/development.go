// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"net/http"

	"github.com/bilus/live-templ/interpreter"
)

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
