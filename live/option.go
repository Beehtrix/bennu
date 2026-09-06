// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import "net/http"

// Option configures how a page is served. Handler applies each one to
// the page it registers.
type Option func(*livePage)

// WithSession registers the read that fills the session at the dead
// render: what it returns goes into the signed token and comes back as
// lv.Session on every later mount. The map goes to the unencrypted (but
// signed) token the client holds, so keep it small and free of secrets.
func WithSession(read func(r *http.Request) (map[string]string, error)) Option {
	return func(p *livePage) { p.session = read }
}
