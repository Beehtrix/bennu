// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package livegen holds what the bennu CLI's generated code calls and names,
// behind one import the generated files add themselves.
package livegen

import (
	"fmt"

	"github.com/a-h/templ"

	"github.com/bilus/bennu/internal/interpreter"
	"github.com/bilus/bennu/internal/message"
	"github.com/bilus/bennu/internal/read"
)

// URL is a URL attribute's value the way templ writes it: a SafeURL as it
// is, any other string through templ's sanitizer.
func URL[T ~string](s T) string {
	u, err := templ.JoinURLErrs(s)
	if err != nil {
		panic(fmt.Sprintf("live: internal error: JoinURLErrs joins the errors it is given, none were given, and it returned %v", err))
	}
	return string(u)
}

// Event is a browser event, delivered to the handler it names.
type Event = message.Event

// DispatchTable names the interpreter's table for the generated code.
type DispatchTable = interpreter.DispatchTable

// Param reads a handler parameter from the event, for the generated table.
func Param[T read.Readable](e Event, name string) (T, error) {
	s, ok := e.Value(name)
	if !ok {
		var none T
		return none, fmt.Errorf("event %s: no value for %s", e.Method, name)
	}
	v, err := read.FromString[T](s)
	if err != nil {
		return v, fmt.Errorf("event %s: %s: %w", e.Method, name, err)
	}
	return v, nil
}

// Arg is the compile-time witness of a phx-value expression type;
// the bennu CLI wraps the expression in Arg for the parameter's type, in the
// tree rendering function, so an expression of another type is a
// compile error.
func Arg[T read.Readable](v T) T { return v }
