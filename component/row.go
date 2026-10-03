// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package component

import (
	"fmt"
	"strings"
)

// RowID builds a row id from the name and keys formatted by KeySegment.
func RowID(name string, keys ...any) string {
	var b strings.Builder
	b.WriteString(name)
	for _, key := range keys {
		b.WriteString("[" + KeySegment(key) + "]")
	}
	return b.String()
}

// KeySegment formats a key and escapes only slashes, colons and percent signs.
func KeySegment(key any) string {
	return keyEscaper.Replace(fmt.Sprint(key))
}

// keyEscaper percent-encodes slashes, colons and percent signs, leaving brackets unchanged.
var keyEscaper = strings.NewReplacer("%", "%25", "/", "%2F", ":", "%3A")
