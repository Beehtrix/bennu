// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package fragment renders Go source fragments that have parameters.
package fragment

import (
	"fmt"
	"go/scanner"
	"go/token"
	"io"
	"iter"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Fragment is a piece of Go text with parameters.
type Fragment struct {
	name   string
	text   string
	params []string
}

// New is the fragment with the parameters of its template.
func New(name, text string) Fragment {
	return Fragment{name: name, text: text, params: paramsOf(text)}
}

// Name is the first word of the fragment's header.
func (f Fragment) Name() string {
	return f.name
}

// Text is the fragment's template, with its parameters in place.
func (f Fragment) Text() string {
	return f.text
}

// ParamNames is the fragment's parameter names, sorted, each once.
func (f Fragment) ParamNames() []string {
	return slices.Clone(f.params)
}

// isParam reports whether a name is a parameter.
func isParam(lit string, tok token.Token) bool {
	if tok != token.IDENT {
		return false
	}
	if !strings.HasPrefix(lit, "_") {
		return false
	}

	r, _ := utf8.DecodeRuneInString(lit[1:])
	return unicode.IsLetter(r)
}

// paramTokens is the offset and the name of each parameter token in the text.
func paramTokens(text string) iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		fset := token.NewFileSet()
		file := fset.AddFile("", fset.Base(), len(text))
		var s scanner.Scanner
		s.Init(file, []byte(text), nil, 0)
		for {
			pos, tok, lit := s.Scan()
			if tok == token.EOF {
				return
			}
			if isParam(lit, tok) && !yield(file.Offset(pos), lit) {
				return
			}
		}
	}
}

// paramsOf is the parameter names of the text, sorted alphabetically.
func paramsOf(text string) []string {
	names := map[string]bool{}
	for _, name := range paramTokens(text) {
		names[name] = true
	}
	return slices.Sorted(maps.Keys(names))
}

// Args holds the snippet to put in place of each parameter.
type Args map[string]string

// RenderTo writes the template to w, each parameter replaced by its argument.
func (f Fragment) RenderTo(w io.Writer, args Args) error {
	if err := f.checkArgs(args); err != nil {
		return err
	}
	last := 0
	for at, name := range paramTokens(f.text) {
		if _, err := io.WriteString(w, f.text[last:at]); err != nil {
			return err
		}
		if _, err := io.WriteString(w, args[name]); err != nil {
			return err
		}
		last = at + len(name)
	}
	_, err := io.WriteString(w, f.text[last:])
	return err
}

// Render is the fragment with every parameter replaced by its argument.
func (f Fragment) Render(args Args) (string, error) {
	var out strings.Builder
	if err := f.RenderTo(&out, args); err != nil {
		return "", err
	}
	return out.String(), nil
}

// checkArgs rejects a parameter without an argument, and the other way round.
func (f Fragment) checkArgs(args Args) error {
	for _, name := range f.params {
		if _, ok := args[name]; !ok {
			return fmt.Errorf("fragment %s: no argument for %s", f.name, name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(args)) {
		if !slices.Contains(f.params, name) {
			return fmt.Errorf("fragment %s: no parameter %s", f.name, name)
		}
	}
	return nil
}
