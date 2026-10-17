// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package event

import (
	"fmt"

	"github.com/bilus/bennu/internal/livectx"
)

// Handler runs one method of the state with the event's values.
type Handler func(lv livectx.Ctx, e ClientEvent) error

// Table is a state type's event dispatch table, from event keys
// to handlers. The bennu CLI writes one per state type, from the template's
// livegen.On calls and the methods' signatures.
type Table map[string]Handler

// Dispatcher is what a state type with a dispatch table satisfies.
type Dispatcher interface{ DispatchTable() Table }

// DispatchClientEvent runs the entry of the page's table, for a name without an id, or
// the handler of the nested component the name's id leads to.
func DispatchClientEvent(lv livectx.Ctx, state any, e ClientEvent) error {
	traceBookmark(eventLabel(e))
	if e.Method.id.IsEmpty() {
		return dispatchTo(lv, state, e)
	}
	return dispatchNested(lv, e)
}

// traceBookmark adds a drille bookmark. A drille build gives it a body.
//
//drille:bookmark
func traceBookmark(label string) {}

// eventLabel names an event for a drille bookmark, with its form input.
func eventLabel(e ClientEvent) string {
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

// dispatchNested runs the recorded component's entry, and ignores an unrecorded one.
func dispatchNested(lv livectx.Ctx, e ClientEvent) error {
	target, ok := livectx.TargetOf(lv, e.Method.id)
	if !ok {
		lv.Warn("an event for a component the last render did not include", "event", e.Method.String())
		return nil
	}
	return dispatchTo(livectx.Within(lv, e.Method.id), target, e)
}

// dispatchTo runs the state's entry under the method's key, and fails without one.
func dispatchTo(lv livectx.Ctx, state any, e ClientEvent) error {
	key := e.Method.Key()
	handler, ok := entry(state, key)
	if !ok {
		return fmt.Errorf("no handler %q on %T: run bennu", key, state)
	}
	return handler(lv, e)
}
