// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import (
	"fmt"

	"github.com/bilus/bennu/internal/message"
	"github.com/bilus/bennu/internal/read"
)

// Handler runs one method of the state with the event's values.
type Handler func(lv Ctx, e message.Event) error

// DispatchTable is a state type's event dispatch table, from event keys
// to handlers. The bennu CLI writes one per state type, from the template's
// bennu.On calls and the methods' signatures.
type DispatchTable map[string]Handler

// Dispatcher is what a state type with a dispatch table satisfies.
type Dispatcher interface{ DispatchTable() DispatchTable }

// Dispatch runs the entry the event's name has in the page's table, or
// the handler of the nested component the name leads to.
func Dispatch(lv Ctx, state any, e message.Event) error {
	traceBookmark(eventLabel(e))
	if handler, ok := entry(state, e.Method.String()); ok {
		return handler(lv, e)
	}
	return dispatchNested(lv, state, e)
}

// traceBookmark adds a drille bookmark. A drille build gives it a body.
//
//drille:bookmark
func traceBookmark(label string) {}

// eventLabel names an event for a drille bookmark, with its form input.
func eventLabel(e message.Event) string {
	if target, ok := e.Value("_target"); ok && target != "" {
		return e.Method.String() + " " + target
	}
	return e.Method.String()
}

// entry is the state's dispatch table entry under name, when it has one.
func entry(state any, name string) (Handler, bool) {
	table, ok := state.(Dispatcher)
	if !ok {
		return nil, false
	}
	handler, ok := table.DispatchTable()[name]
	return handler, ok
}

// Param reads the event's value for a handler parameter as T, through
// the read package. The bennu CLI calls it from the dispatch table, once per
// parameter, with the parameter's name taken from the key of the phx-
// value attribute.
func Param[T read.Readable](e message.Event, name string) (T, error) {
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

// dispatchNested runs the recorded component's entry, and ignores an unrecorded one.
func dispatchNested(lv Ctx, state any, e message.Event) error {
	target, ok := lv.targetOf(e.Method.ID)
	if !ok {
		lv.Warn("an event for a component the last render did not include", "event", e.Method.String())
		return nil
	}
	key := e.Method.Key()
	handler, ok := entry(target, key)
	if !ok {
		return fmt.Errorf("no handler %q on %T: run bennu", key, target)
	}
	for _, id := range e.Method.ID.Segments() {
		lv = lv.WithID(id)
	}
	return handler(lv, e)
}
