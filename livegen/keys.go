// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livegen

import (
	"fmt"
	"strings"

	"github.com/bilus/bennu/internal/tree"
)

// NewKeys creates the set of keys a dead render checks a loop against.
func NewKeys() *tree.Keys { return tree.NewKeys() }

// RowID builds a row id from the name and keys formatted by keySegment.
func RowID(name string, keys ...any) string {
	var b strings.Builder
	b.WriteString(name)
	for _, key := range keys {
		b.WriteString("[" + keySegment(key) + "]")
	}
	return b.String()
}

// keySegment formats a key and escapes only slashes, colons and percent signs.
func keySegment(key any) string {
	return keyEscaper.Replace(fmt.Sprint(key))
}

// keyEscaper encodes the characters component's names give a meaning: the
// slash between an id's segments and the colon before a method's name,
// which livectx.NewID rejects inside a segment, and the percent sign of
// an escape. Brackets stay as they are.
var keyEscaper = strings.NewReplacer("%", "%25", "/", "%2F", ":", "%3A")
