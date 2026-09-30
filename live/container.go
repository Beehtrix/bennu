// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// container encloses a view's markup in a div with its ID and tokens.
// It inserts attrs immediately after the ID attribute, allowing callers
// to mark the main page with data-phx-main.
func container(id, attrs, session, static, inner string) string {
	return fmt.Sprintf(
		`<div id="%s"%s data-phx-session="%s" data-phx-static="%s">%s</div>`,
		id, attrs, session, static, inner)
}

// viewID hashes the view name into a stable DOM ID without slashes.
// The client uses this ID to construct the view's channel topic.
func viewID(name string) string {
	sum := sha256.Sum256([]byte(name))
	return "phx-" + hex.EncodeToString(sum[:4])
}
