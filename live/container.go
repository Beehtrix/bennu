// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// container wraps markup in a div, with the session token and the
// static token.
func container(id, session, static, inner string) string {
	return fmt.Sprintf(
		`<div id="%s" data-phx-main data-phx-session="%s" data-phx-static="%s">%s</div>`,
		id, session, static, inner)
}

// pageID is the DOM id and channel topic for a page, derived from its
// path so it is stable across builds and holds no slashes.
func pageID(path string) string {
	sum := sha256.Sum256([]byte(path))
	return "phx-" + hex.EncodeToString(sum[:4])
}
