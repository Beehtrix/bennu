// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc

import (
	"fmt"
	"strings"
)

// Marked returns the text between a marker to path:line:col and one back.
func Marked(text, path string, line, col int) (string, error) {
	if strings.Contains(text, atMarkerPrefix) || strings.Contains(text, backMarker) {
		return "", fmt.Errorf("gosrc: the excerpt %q contains a line marker", text)
	}
	return fmt.Sprintf("%s%s:%d:%d@*/%s%s", atMarkerPrefix, path, line, col, text, backMarker), nil
}

// atMarkerPrefix and backMarker stand in for the two directives until
// PlaceDirectives writes them.
const (
	atMarkerPrefix = "/*@at "
	backMarker     = "/*@back@*/"
)

// PlaceDirectives writes a line directive over each marker of the formatted file.
func PlaceDirectives(src []byte, generatedPath string) []byte {
	text := string(src)
	for {
		i := strings.Index(text, atMarkerPrefix)
		if i < 0 {
			break
		}
		end := strings.Index(text[i:], "@*/") + i
		spec := text[i+len(atMarkerPrefix) : end]
		head := strings.TrimSuffix(text[:i], " ")
		rest := strings.TrimPrefix(text[end+len("@*/"):], " ")
		text = fmt.Sprintf("%s/*line %s*/%s", head, spec, rest)
	}
	for {
		i := strings.Index(text, backMarker)
		if i < 0 {
			break
		}
		head := strings.TrimSuffix(text[:i], " ")
		tail := strings.TrimPrefix(text[i+len(backMarker):], " ")
		line := 1 + strings.Count(head, "\n")
		start := len(head) - strings.LastIndex(head, "\n")
		directive := fmt.Sprintf("/*line %s:%d:%d*/", generatedPath, line, start)
		for width := 0; width != len(directive); {
			width = len(directive)
			directive = fmt.Sprintf("/*line %s:%d:%d*/", generatedPath, line, start+width)
		}
		text = head + directive + tail
	}
	return []byte(text)
}
