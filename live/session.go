// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import "time"

// sessionToken holds the claims signed into data-phx-session and returned
// by the client on join. It does not contain the view's state.
type sessionToken struct {
	View    string            `json:"v"`
	URL     string            `json:"u"`
	Session map[string]string `json:"s,omitempty"`
}

// staticToken holds the claims signed into data-phx-static for a join.
// Its view name must match the name in the session token.
type staticToken struct {
	View string `json:"v"`
}

// sessionMaxAge is how long a signed token stays valid: two weeks.
const sessionMaxAge = 14 * 24 * time.Hour
