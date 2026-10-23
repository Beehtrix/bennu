// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package srcmatch compares source text with a pattern that holds metavariables for generated names.
package srcmatch

import (
	"fmt"
	"unicode"
	"unicode/utf8"
)

// Match compares src with the pattern and returns the bindings of its metavariables.
// A metavariable, $1, stands for one identifier of src: the same at every repeat,
// and another one than any other metavariable's.
func Match(pattern, src string) (map[string]string, error) {
	pat, toks := tokens(pattern), tokens(src)
	bound := map[string]string{}  // each metavariable's identifier
	holder := map[string]string{} // the metavariable of each bound identifier
	for i := 0; ; i++ {
		p, s := pat[i], toks[i]
		switch {
		case p.kind != metaToken:
			if p.text != s.text {
				return nil, fmt.Errorf("%s: got %s, want %s", s.at(), s.text, p.text)
			}
			if p.kind == endToken {
				return bound, nil
			}
		case s.kind != identToken:
			return nil, fmt.Errorf("%s: got %s, want an identifier for %s", s.at(), s.text, p.text)
		case bound[p.text] != "" && bound[p.text] != s.text:
			return nil, fmt.Errorf("%s: got %s, want %s, bound to %s", s.at(), s.text, p.text, bound[p.text])
		case bound[p.text] == "" && holder[s.text] != "":
			return nil, fmt.Errorf("%s: %s binds %s, the binding of %s", s.at(), p.text, s.text, holder[s.text])
		default:
			bound[p.text], holder[s.text] = s.text, p.text
		}
	}
}

// tokenKind tells identifiers, metavariables, strings and the end from other characters.
type tokenKind int

const (
	identToken tokenKind = iota
	metaToken
	stringToken
	otherToken // a character, or a number
	endToken
)

// token is an identifier, a metavariable, a string, a character or the end of a text.
type token struct {
	kind      tokenKind
	text      string
	line, col int
}

// at returns the token's position as line:col.
func (t token) at() string { return fmt.Sprintf("%d:%d", t.line, t.col) }

// tokens splits a text into tokens, with the end last. Spacing separates tokens.
func tokens(text string) []token {
	var list []token
	line, col := 1, 1
	for i := 0; i < len(text); {
		r, w := utf8.DecodeRuneInString(text[i:])
		if r == '\n' {
			line, col, i = line+1, 1, i+1
			continue
		}
		if unicode.IsSpace(r) {
			col, i = col+1, i+w
			continue
		}
		t := token{kind: otherToken, line: line, col: col}
		n := w
		switch {
		case r == '$' && digitAt(text, i+1):
			t.kind = metaToken
			n = 1 + span(text[i+1:], unicode.IsDigit)
		case r == '_' || unicode.IsLetter(r):
			t.kind = identToken
			n = span(text[i:], isWordRune)
		case unicode.IsDigit(r):
			n = span(text[i:], isWordRune)
		case r == '"' || r == '\'' || r == '`':
			t.kind = stringToken
			n = stringEnd(text[i:], r)
		}
		t.text = text[i : i+n]
		list = append(list, t)
		for _, c := range t.text {
			if c == '\n' {
				line, col = line+1, 1
			} else {
				col++
			}
		}
		i += n
	}
	return append(list, token{kind: endToken, text: "the end", line: line, col: col})
}

// digitAt reports a digit at the byte position.
func digitAt(text string, i int) bool {
	return i < len(text) && text[i] >= '0' && text[i] <= '9'
}

// isWordRune reports a letter, a digit or an underscore.
func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// span returns the length of the longest prefix of runes that ok accepts.
func span(text string, ok func(rune) bool) int {
	for i, r := range text {
		if !ok(r) {
			return i
		}
	}
	return len(text)
}

// stringEnd returns the length of the string literal that quote opens, or of the whole text.
func stringEnd(text string, quote rune) int {
	for i := 1; i < len(text); {
		r, w := utf8.DecodeRuneInString(text[i:])
		switch {
		case r == '\\' && quote != '`':
			_, next := utf8.DecodeRuneInString(text[i+w:])
			i += w + next
		case r == quote:
			return i + w
		default:
			i += w
		}
	}
	return len(text)
}
