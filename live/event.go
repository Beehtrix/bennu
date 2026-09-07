// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"

	"github.com/a-h/templ"
	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/read"
)

// On returns the event name of a handler method, for a phx-* attribute:
// phx-click={ live.On(c.Inc) }. The name is the method's own, so
// renaming the method renames the event.
func On(f any) string {
	v := reflect.ValueOf(f)
	if v.Kind() != reflect.Func {
		panic(fmt.Sprintf("live: On wants a method, got %T", f))
	}
	full := runtime.FuncForPC(v.Pointer()).Name()
	return strings.TrimSuffix(full[strings.LastIndexByte(full, '.')+1:], "-fm")
}

// URL is a URL attribute's value the way templ writes it: a SafeURL as it
// is, any other string through templ's sanitizer.
func URL[T ~string](s T) string {
	u, err := templ.JoinURLErrs(s)
	if err != nil {
		panic(fmt.Sprintf("live: internal error: JoinURLErrs joins the errors it is given, none were given, and it returned %v", err))
	}
	return string(u)
}

// Event is a browser event, delivered to the handler it names. The
// interpreter declares it, for the same reason it declares Ctx.
type Event = interpreter.Event

// DispatchTable is a state type's event dispatch table, from event names
// to handlers. livegen writes one per state type, from the template's
// live.On calls and the methods' signatures.
type DispatchTable map[string]func(lv Ctx, e Event) error

// dispatcher is what a state type with a dispatch table satisfies.
type dispatcher interface{ DispatchTable() DispatchTable }

// dispatch looks the event's name up in the state's dispatch table and
// runs the entry.
func dispatch(lv Ctx, state any, e Event) error {
	table, ok := state.(dispatcher)
	if !ok {
		return fmt.Errorf("live: %T has no dispatch table: run livegen", state)
	}
	handler, ok := table.DispatchTable()[e.Name]
	if !ok {
		return fmt.Errorf("live: no handler %q on %T", e.Name, state)
	}
	return handler(lv, e)
}

// Param reads the event's value for a handler parameter as T, through
// the read package. livegen calls it from the dispatch table, once per
// parameter, with the parameter's name taken from the key of the phx-
// value attribute.
func Param[T read.Readable](e Event, name string) (T, error) {
	s, ok := e.Value(name)
	if !ok {
		var none T
		return none, fmt.Errorf("live: event %s: no value for %s", e.Name, name)
	}
	v, err := read.FromString[T](s)
	if err != nil {
		return v, fmt.Errorf("live: event %s: %s: %w", e.Name, name, err)
	}
	return v, nil
}

// Arg is the compile-time witness of a phx-value expression type;
// livegen wraps the expression in Arg for the parameter's type, in the
// tree rendering function, so an expression of another type is a
// compile error.
func Arg[T read.Readable](v T) T { return v }
