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
// phx-click={ live.On(lv, c.Inc) }. The name is the method's own, behind
// the id of the instance lv renders.
func On(lv Ctx, f any) string {
	v := reflect.ValueOf(f)
	if v.Kind() != reflect.Func {
		panic(fmt.Sprintf("live: On wants a method, got %T", f))
	}
	full := runtime.FuncForPC(v.Pointer()).Name()
	method := strings.TrimSuffix(full[strings.LastIndexByte(full, '.')+1:], "-fm")
	return eventName(lv.ID(), method)
}

// eventName is the method's name behind the instance's id and a colon,
// or the name alone for the page.
func eventName(id, method string) string {
	if id == "" {
		return method
	}
	return id + ":" + method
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

// parent is a state with nested instances, reached by id through Child.
type parent interface{ Child(id string) (any, bool) }

// dispatch walks the event's ids to the instance it names, then looks
// the method up in that instance's dispatch table and runs the entry.
func dispatch(lv Ctx, state any, e Event) error {
	ids, method := splitEventName(e.Name)
	for _, id := range ids {
		p, ok := state.(parent)
		if !ok {
			return fmt.Errorf("live: event %s: %T has no nested instances", e.Name, state)
		}
		if state, ok = p.Child(id); !ok {
			return fmt.Errorf("live: event %s: no instance %q in %T", e.Name, id, p)
		}
		lv = lv.WithID(id)
	}
	table, ok := state.(dispatcher)
	if !ok {
		return fmt.Errorf("live: %T has no dispatch table: run livegen", state)
	}
	handler, ok := table.DispatchTable()[method]
	if !ok {
		return fmt.Errorf("live: no handler %q on %T", method, state)
	}
	return handler(lv, e)
}

// splitEventName is an event name's ids and method.
func splitEventName(name string) ([]string, string) {
	id, method, ok := strings.Cut(name, ":")
	if !ok {
		return nil, name
	}
	return strings.Split(id, "/"), method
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
