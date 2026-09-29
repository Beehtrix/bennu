// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc

import (
	"bytes"
	"fmt"
	"go/scanner"
	"go/token"
	"iter"
	"strings"
)

// Marked returns the text between a marker to path:line:col and one back.
func Marked(text, path string, line, col int) (string, error) {
	for range markers([]byte(text)) {
		return "", fmt.Errorf("gosrc: the excerpt %q contains a line marker", text)
	}
	return fmt.Sprintf("%s%s:%d:%d@*/%s%s", atMarkerPrefix, path, line, col, text, backMarker), nil
}

// markers yields the offset and the text of each marker comment of a source.
func markers(src []byte) iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		fset := token.NewFileSet()
		file := fset.AddFile("", fset.Base(), len(src))
		var s scanner.Scanner
		s.Init(file, src, nil, scanner.ScanComments)
		for pos, tok, lit := s.Scan(); tok != token.EOF; pos, tok, lit = s.Scan() {
			_, opening := atDirective(lit)
			if tok != token.COMMENT || !opening && lit != backMarker {
				continue
			}
			if !yield(file.Offset(pos), lit) {
				return
			}
		}
	}
}

// atMarkerPrefix and backMarker stand in for the two directives until
// PlaceDirectives writes them.
const (
	atMarkerPrefix = "/*@at "
	backMarker     = "/*@back@*/"
)

// PlaceDirectives writes a line directive over each marker comment of the formatted file.
func PlaceDirectives(src []byte, generatedPath string) []byte {
	var out []byte
	copied := 0
	for offset, marker := range markers(src) {
		out = append(out, bytes.TrimSuffix(src[copied:offset], []byte(" "))...)
		directive, opening := atDirective(marker)
		if !opening {
			directive = backDirective(out, generatedPath)
		}
		out = append(out, directive...)
		copied = offset + len(marker)
		if copied < len(src) && src[copied] == ' ' {
			copied++
		}
	}
	return append(out, src[copied:]...)
}

// atDirective returns the line directive of an opening marker.
func atDirective(marker string) (string, bool) {
	spec, opens := strings.CutPrefix(marker, atMarkerPrefix)
	spec, closes := strings.CutSuffix(spec, "@*/")
	return "/*line " + spec + "*/", opens && closes
}

// backDirective returns the line directive to the position right after itself.
func backDirective(out []byte, generatedPath string) string {
	line := 1 + bytes.Count(out, []byte("\n"))
	start := len(out) - bytes.LastIndexByte(out, '\n')
	directive := fmt.Sprintf("/*line %s:%d:%d*/", generatedPath, line, start)
	for width := 0; width != len(directive); {
		width = len(directive)
		directive = fmt.Sprintf("/*line %s:%d:%d*/", generatedPath, line, start+width)
	}
	return directive
}
