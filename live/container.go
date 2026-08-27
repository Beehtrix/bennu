// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// container wraps markup in the boot div.
func container(id, session, inner string) string {
	return fmt.Sprintf(
		`<div id="%s" data-phx-main data-phx-session="%s" data-phx-static="%s">%s</div>`,
		id, session, token(), inner)
}

// token is random hex, sixteen bytes.
func token() string {
	b := make([]byte, 16)
	// crypto/rand.Read is documented never to fail.
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// pageID is the DOM id and channel topic for a page, derived from its path so
// it is stable across builds and holds no slashes.
func pageID(path string) string {
	sum := sha256.Sum256([]byte(path))
	return "phx-" + hex.EncodeToString(sum[:4])
}
