// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import "time"

// sessionToken is the token data-phx-session carries and the client
// echoes back at the join. It holds no view state.
type sessionToken struct {
	View    string            `json:"v"`
	URL     string            `json:"u"`
	Session map[string]string `json:"s,omitempty"`
}

// staticToken is the token data-phx-static carries, echoed at the join
// the same way. The view's name binds it to its session token.
type staticToken struct {
	View string `json:"v"`
}

// sessionMaxAge is how long a signed token stays valid: two weeks.
const sessionMaxAge = 14 * 24 * time.Hour
