// Package generr defines the errors that the generator reports for a templ
// file.
package generr

import (
	"errors"
	"fmt"

	"github.com/a-h/parse"
	parser "github.com/a-h/templ/parser/v2"
)

// NewSyntaxError returns an error at a position. The format may wrap another
// error with %w.
func NewSyntaxError(at parser.Position, format string, args ...any) error {
	return syntaxError{at: at, err: fmt.Errorf(format, args...)}
}

// WrapTemplateError wraps an error of a templ file. When it wraps an error
// created using NewSyntaxError, or parser.ParseError, the error
// message reports the path and position of the error in the templ file,
// example:
//
//	app/counter.templ:5:1: <div>: close tag not found
func WrapTemplateError(path string, err error) error {
	return templateError{path: path, err: err}
}

// syntaxError is an error with its position in the templ file.
type syntaxError struct {
	at  parser.Position
	err error
}

// Error returns the error as line:col: message, both counted from one.
func (e syntaxError) Error() string {
	return fmt.Sprintf("%d:%d: %v", e.at.Line+1, e.at.Col+1, e.err)
}

// templateError is an error with its path and position in the templ file.
type templateError struct {
	path string
	err  error
}

// Error returns the error as path:line:col: message, or as path: message
// for an error without a position.
func (e templateError) Error() string {
	var parseErr parse.ParseError
	switch {
	case errors.As(e.err, &parseErr):
		// templ's own text puts the place at the end, with the column
		// counted from zero.
		return fmt.Sprintf("%s:%d:%d: %s", e.path, parseErr.Pos.Line+1, parseErr.Pos.Col+1, parseErr.Msg)
	case errors.As(e.err, new(syntaxError)):
		return fmt.Sprintf("%s:%v", e.path, e.err)
	}
	return fmt.Sprintf("%s: %v", e.path, e.err)
}
