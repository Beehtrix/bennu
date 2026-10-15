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

// DispatchClientEvent runs the entry the event's name has in the page's table, or
// the handler of the nested component the name leads to.
func DispatchClientEvent(lv livectx.Ctx, state any, e ClientEvent) error {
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
func dispatchNested(lv livectx.Ctx, state any, e ClientEvent) error {
	target, ok := livectx.TargetOf(lv, e.Method.ID)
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
