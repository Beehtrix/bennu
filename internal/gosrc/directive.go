// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc

import (
	"bytes"
	"fmt"
	"go/scanner"
	"go/token"
	"iter"
	"path/filepath"
	"strconv"
	"strings"
)

// Marked returns the text between a marker to path:line:col and one back.
// The marker names the file by the base name of path. The text may hold
// marked texts of its own.
func Marked(text, path string, line, col int) (string, error) {
	at := position{file: filepath.Base(path), line: line, col: col}
	return at.marker() + text + backMarker, nil
}

// markers yields the offset and the text of each marker comment of a source.
func markers(src []byte) iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		fset := token.NewFileSet()
		file := fset.AddFile("", fset.Base(), len(src))
		var s scanner.Scanner
		s.Init(file, src, nil, scanner.ScanComments)
		for pos, tok, lit := s.Scan(); tok != token.EOF; pos, tok, lit = s.Scan() {
			_, opening := markerPosition(lit)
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

// PlaceDirectives replaces marker comments in formatted source with line directives.
// Directives back into the generated file use the base name of generatedPath.
// A marked text inside another returns to the outer text's place.
func PlaceDirectives(src []byte, generatedPath string) []byte {
	generated := filepath.Base(generatedPath)
	var out []byte
	var open []position // the place reached in each marked text around the offset, outermost first
	copied := 0
	for offset, marker := range markers(src) {
		text := bytes.TrimSuffix(src[copied:offset], []byte(" "))
		out = append(out, text...)
		for i := range open {
			open[i] = open[i].after(text)
		}
		if at, opening := markerPosition(marker); opening {
			open = append(open, at)
			out = append(out, at.directive()...)
		} else {
			open = open[:max(len(open)-1, 0)]
			if len(open) > 0 {
				out = append(out, open[len(open)-1].directive()...)
			} else {
				out = append(out, backDirective(out, generated)...)
			}
		}
		copied = offset + len(marker)
		if copied < len(src) && src[copied] == ' ' {
			copied++
		}
	}
	return append(out, src[copied:]...)
}

// position is a place in the file that a marker names.
type position struct {
	file      string
	line, col int
}

// markerPosition returns the place that an opening marker names.
func markerPosition(marker string) (position, bool) {
	spec, opens := strings.CutPrefix(marker, atMarkerPrefix)
	spec, closes := strings.CutSuffix(spec, "@*/")
	if !opens || !closes {
		return position{}, false
	}
	rest, col, hasCol := cutLastNumber(spec)
	file, line, hasLine := cutLastNumber(rest)
	return position{file: file, line: line, col: col}, hasCol && hasLine
}

// cutLastNumber splits "head:12" into head and 12.
func cutLastNumber(s string) (string, int, bool) {
	i := strings.LastIndexByte(s, ':')
	if i < 0 {
		return "", 0, false
	}
	n, err := strconv.Atoi(s[i+1:])
	return s[:i], n, err == nil
}

// marker returns the opening marker of the place.
func (p position) marker() string {
	return fmt.Sprintf("%s%s:%d:%d@*/", atMarkerPrefix, p.file, p.line, p.col)
}

// directive returns the line directive to the place.
func (p position) directive() string {
	return fmt.Sprintf("/*line %s:%d:%d*/", p.file, p.line, p.col)
}

// after returns the place that follows the text, which starts at p.
func (p position) after(text []byte) position {
	if n := bytes.Count(text, []byte("\n")); n > 0 {
		p.line += n
		p.col = 1
		text = text[bytes.LastIndexByte(text, '\n')+1:]
	}
	p.col += len(text)
	return p
}

// backDirective returns the line directive to the position right after itself.
func backDirective(out []byte, generated string) string {
	line := 1 + bytes.Count(out, []byte("\n"))
	start := len(out) - bytes.LastIndexByte(out, '\n')
	directive := fmt.Sprintf("/*line %s:%d:%d*/", generated, line, start)
	for width := 0; width != len(directive); {
		width = len(directive)
		directive = fmt.Sprintf("/*line %s:%d:%d*/", generated, line, start+width)
	}
	return directive
}
