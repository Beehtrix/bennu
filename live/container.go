// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// container wraps markup in the boot div.
func container(inner string) string {
	return fmt.Sprintf(
		`<div id="phx-%s" data-phx-main data-phx-session="%s" data-phx-static="%s">%s</div>`,
		token(), token(), token(), inner)
}

// token is random hex, sixteen bytes.
func token() string {
	b := make([]byte, 16)
	// crypto/rand.Read is documented never to fail.
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
