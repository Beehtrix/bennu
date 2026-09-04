// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import "time"

// sessionToken is what data-phx-session carries: the page's identity and
// its session, never view state. The client echoes it back at the join.
type sessionToken struct {
	Path    string            `json:"p"`
	URL     string            `json:"u"`
	Session map[string]string `json:"s,omitempty"`
}

// staticToken is what data-phx-static carries, echoed at the join the
// same way. The path binds it to its session token; nothing else rides
// in it yet.
type staticToken struct {
	Path string `json:"p"`
}

// sessionMaxAge is how long a signed token stays valid: two weeks.
const sessionMaxAge = 14 * 24 * time.Hour
