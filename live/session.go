// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import "time"

// sessionToken is the token data-phx-session carries and the client
// echoes back at the join. It holds no view state.
type sessionToken struct {
	Path    string            `json:"p"`
	URL     string            `json:"u"`
	Session map[string]string `json:"s,omitempty"`
}

// staticToken is the token data-phx-static carries, echoed at the join
// the same way. The path binds it to its session token.
type staticToken struct {
	Path string `json:"p"`
}

// sessionMaxAge is how long a signed token stays valid: two weeks.
const sessionMaxAge = 14 * 24 * time.Hour
