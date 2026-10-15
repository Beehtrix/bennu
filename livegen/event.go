// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package livegen holds what the bennu CLI's generated code calls and names,
// behind one import the generated files add themselves.
package livegen

import (
	"fmt"

	"github.com/a-h/templ"

	"github.com/bilus/bennu/internal/event"
	"github.com/bilus/bennu/internal/livectx"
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
type Event = event.ClientEvent

// DispatchTable names the dispatch table for the generated code.
type DispatchTable = event.Table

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

// On returns the event name of the key under lv's id.
// The bennu CLI writes the key; the compiler alone reads the method.
func On(lv livectx.Ctx, key string, method any) string {
	return event.Name(lv.ID(), key)
}

// Method is the compile-time witness of a handler's signature; the bennu CLI
// wraps the method in Method for the signature its dispatch entry calls, in
// the tree rendering function, so a method of another signature is a
// compile error.
func Method[F any](f F) F { return f }
