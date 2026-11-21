package emit

import (
	"errors"
	"fmt"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/generator2/info"
)

// syntaxError is an error with its position in the templ file.
type syntaxError struct {
	at  parser.Position
	err error
}

// newSyntaxError returns an error at a position of the templ file. The format
// may wrap another error with %w.
func newSyntaxError(at parser.Position, format string, args ...any) error {
	return syntaxError{at: at, err: fmt.Errorf(format, args...)}
}

// Error returns the error as line:col: message, both counted from one.
func (e syntaxError) Error() string {
	return fmt.Sprintf("%d:%d: %v", e.at.Line+1, e.at.Col+1, e.err)
}

func (e syntaxError) Unwrap() error {
	return e.err
}

// templateError is an error with its path and position in the templ file.
type templateError struct {
	f   info.TemplFile
	err error
}

// Error returns the error as path:line:col: message, or as path: message for
func (e templateError) Error() string {
	if errors.As(e.err, &syntaxError{}) {
		return fmt.Sprintf("%s:%v", e.f.Path(), e.err)
	}
	return fmt.Sprintf("%s: %v", e.f.Path(), e.err)
}

// newTemplateError returns an error of a templ file as path:line:col: message,
// or as path: message for an error without a position.
func newTemplateError(f info.TemplFile, err error) error {
	return templateError{f: f, err: err}
}
