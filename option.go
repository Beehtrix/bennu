// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package bennu

import "net/http"

// Option applies a page setting when Handler registers the view.
// Each option receives that view before the handler serves requests.
type Option func(*view)

// WithSession supplies the session map during the initial HTTP render.
// The signed token preserves this map as lv.Session for later mounts.
// Signing does not encrypt the map: the client can read its contents.
// Keep the map small and do not include secrets.
func WithSession(read func(r *http.Request) (map[string]string, error)) Option {
	return func(v *view) { v.session = read }
}
