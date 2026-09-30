// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package component

import "maps"

// Event is a client's event for a handler method, with the values it sent.
type Event struct {
	Method Method
	values map[string]string
}

// NewEvent returns a method's event with a copy of the values.
func NewEvent(m Method, values map[string]string) Event {
	return Event{Method: m, values: maps.Clone(values)}
}

// Value returns the named value and whether the client sent it.
func (e Event) Value(key string) (string, bool) {
	v, ok := e.values[key]
	return v, ok
}

// Values returns a copy of the event's values.
func (e Event) Values() map[string]string { return maps.Clone(e.values) }
