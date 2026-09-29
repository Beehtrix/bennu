// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// container wraps a view's markup in a div, with the view's own attributes
// after the id, such as data-phx-main for a page, and the session token and
// the static token.
func container(id, attrs, session, static, inner string) string {
	return fmt.Sprintf(
		`<div id="%s"%s data-phx-session="%s" data-phx-static="%s">%s</div>`,
		id, attrs, session, static, inner)
}

// viewID is the DOM id and channel topic for a view, derived from its
// name so it is stable across builds and holds no slashes.
func viewID(name string) string {
	sum := sha256.Sum256([]byte(name))
	return "phx-" + hex.EncodeToString(sum[:4])
}
