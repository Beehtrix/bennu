// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package form contains types and helpers for handling web forms.
package form

import "strings"

// unusedKey is the key the client sends for an input nobody has used, with the prefix on the last segment.
func unusedKey(name string) string {
	base, listInput := strings.CutSuffix(name, "[]")
	segment, closed := strings.CutSuffix(base, "]")
	if start := strings.LastIndexAny(segment, "[]") + 1; start < len(segment) {
		base = segment[:start] + "_unused_" + segment[start:]
		if closed {
			base += "]"
		}
	}
	if listInput {
		base += "[]"
	}
	return base
}
