// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"

	"github.com/a-h/templ"
	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/read"
)

// On returns a handler method's event name, for a phx-* attribute.
func On(lv Ctx, f any) string {
	v := reflect.ValueOf(f)
	if v.Kind() != reflect.Func {
		panic(fmt.Sprintf("live: On wants a method, got %T", f))
	}
	full := runtime.FuncForPC(v.Pointer()).Name()
	name, ok := strings.CutSuffix(full, "-fm")
	if !ok {
		panic(fmt.Sprintf("live: On wants a method value, got the function %s", full))
	}
	dot := strings.LastIndexByte(name, '.')
	return segment(lv.ID().String(), receiverType(name[:dot])) + ":" + name[dot+1:]
}

// For returns a form field's identity, for a form's for attribute.
func For[T any](lv Ctx, v T) string {
	t := reflect.TypeFor[T]()
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return segment(lv.ID().String(), t.Name())
}

// receiverType is a receiver's type name without its package or pointer.
func receiverType(recv string) string {
	recv = recv[strings.LastIndexByte(recv, '.')+1:]
	return strings.TrimSuffix(strings.TrimPrefix(recv, "(*"), ")")
}

// segment is a type name behind the instance's id.
func segment(id, typ string) string {
	if id == "" {
		return typ
	}
	return id + "/" + typ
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
type Event = component.Event

// DispatchTable is a state type's event dispatch table, from event names
// to handlers. livegen writes one per state type, from the template's
// live.On calls and the methods' signatures.
type DispatchTable map[string]func(lv Ctx, e Event) error

// dispatcher is what a state type with a dispatch table satisfies.
type dispatcher interface{ DispatchTable() DispatchTable }

// dispatch runs the entry the event's name has in the page's table, or
// the handler of the nested instance the name leads to.
func dispatch(lv Ctx, state any, e Event) error {
	if handler, ok := entry(state, e.Method.String()); ok {
		return handler(lv, e)
	}
	return dispatchNested(lv, state, e)
}

// entry is the state's dispatch table entry under name, when it has one.
func entry(state any, name string) (func(Ctx, Event) error, bool) {
	table, ok := state.(dispatcher)
	if !ok {
		return nil, false
	}
	handler, ok := table.DispatchTable()[name]
	return handler, ok
}

// Param reads the event's value for a handler parameter as T, through
// the read package. livegen calls it from the dispatch table, once per
// parameter, with the parameter's name taken from the key of the phx-
// value attribute.
func Param[T read.Readable](e Event, name string) (T, error) {
	s, ok := e.Value(name)
	if !ok {
		var none T
		return none, fmt.Errorf("live: event %s: no value for %s", e.Method.String(), name)
	}
	v, err := read.FromString[T](s)
	if err != nil {
		return v, fmt.Errorf("live: event %s: %s: %w", e.Method.String(), name, err)
	}
	return v, nil
}

// Arg is the compile-time witness of a phx-value expression type;
// livegen wraps the expression in Arg for the parameter's type, in the
// tree rendering function, so an expression of another type is a
// compile error.
func Arg[T read.Readable](v T) T { return v }

// parent is a state with nested instances, reached by id through
// DispatchTarget.
type parent interface{ DispatchTarget(id string) (any, bool) }

// dispatchNested walks an event name's segments to its receiver and runs
// the entry.
func dispatchNested(lv Ctx, state any, e Event) error {
	ids, typ, method, ok := splitEventName(e.Method.String())
	if !ok {
		return fmt.Errorf("live: event %q: want Type:Method", e.Method.String())
	}
	for _, id := range ids {
		next, err := target(state, id, e.Method.String())
		if err != nil {
			return err
		}
		state, lv = next, lv.WithID(id)
	}
	key := typ + ":" + method
	if handler, ok := entry(state, key); ok {
		return handler(lv, e)
	}
	field, err := target(state, typ, e.Method.String())
	if err != nil {
		return err
	}
	handler, ok := entry(field, key)
	if !ok {
		return fmt.Errorf("live: no handler %q on %T: run livegen", key, field)
	}
	return handler(lv, e)
}

// target is what a name's segment names inside state.
func target(state any, segment, event string) (any, error) {
	p, ok := state.(parent)
	if !ok {
		return nil, fmt.Errorf("live: event %s: %T has no nested instances", event, state)
	}
	next, ok := p.DispatchTarget(segment)
	if !ok {
		return nil, fmt.Errorf("live: event %s: no instance %q in %T", event, segment, p)
	}
	return next, nil
}

// splitEventName is an event name's ids, receiver type and method.
func splitEventName(name string) (ids []string, typ, method string, ok bool) {
	prefix, method, ok := strings.Cut(name, ":")
	if !ok || prefix == "" || method == "" {
		return nil, "", "", false
	}
	segments := strings.Split(prefix, "/")
	return segments[:len(segments)-1], segments[len(segments)-1], method, true
}
