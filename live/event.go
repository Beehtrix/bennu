// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"fmt"
	"reflect"
	"runtime"
	"strconv"
	"strings"

	"github.com/bilus/live-templ/interpreter"
)

// On returns the wire name of a handler method, for a phx-* attribute:
// phx-click={ live.On(c.Inc) }. The name is the method's own, so renaming
// the method renames the event.
func On(f any) string {
	v := reflect.ValueOf(f)
	if v.Kind() != reflect.Func {
		panic(fmt.Sprintf("live: On wants a method, got %T", f))
	}
	full := runtime.FuncForPC(v.Pointer()).Name()
	return strings.TrimSuffix(full[strings.LastIndexByte(full, '.')+1:], "-fm")
}

// Event is a browser event: the wire name of the handler, and the
// values the element carried in its phx-value attributes. The interpreter
// declares it, for the same reason it declares Ctx.
type Event = interpreter.Event

// DispatchTable is a state type's event dispatch table: each wire name in
// the page's statics beside the function that binds the event's values
// and calls the method. livegen writes one per state type, from the
// template's live.On calls and the methods' signatures.
type DispatchTable map[string]func(lv Ctx, e Event) error

// dispatcher is what a state type with a dispatch table satisfies.
type dispatcher interface{ DispatchTable() DispatchTable }

// dispatch looks the event's name up in the state's dispatch table and runs
// the entry. A state without a table, a name the table lacks, or a value
// that does not bind is an error.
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

// Bindable is the set of types a handler parameter can take from an
// event's values, which arrive as strings.
type Bindable interface {
	string | int | int64 | float64 | bool
}

// Param reads the event's value for a handler parameter as T. livegen calls it
// from the dispatch table, once per parameter, with the parameter's name taken
// from the key of the phx-value attribute.
func Param[T Bindable](e Event, name string) (T, error) {
	var v T
	s, ok := e.Value(name)
	if !ok {
		return v, fmt.Errorf("live: event %s: no value for %s", e.Name, name)
	}
	var err error
	switch p := any(&v).(type) {
	case *string:
		*p = s
	case *int:
		*p, err = strconv.Atoi(s)
	case *int64:
		*p, err = strconv.ParseInt(s, 10, 64)
	case *float64:
		*p, err = strconv.ParseFloat(s, 64)
	case *bool:
		*p, err = strconv.ParseBool(s)
	}
	if err != nil {
		return v, fmt.Errorf("live: event %s: %s: %w", e.Name, name, err)
	}
	return v, nil
}
