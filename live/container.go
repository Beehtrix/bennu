// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import "fmt"

// container encloses a view's markup in a div with its ID and tokens.
// It inserts attrs immediately after the ID attribute, allowing callers
// to mark the main page with data-phx-main.
func container(id, attrs, session, static, inner string) string {
	return fmt.Sprintf(
		`<div id="%s"%s data-phx-session="%s" data-phx-static="%s">%s</div>`,
		id, attrs, session, static, inner)
}
