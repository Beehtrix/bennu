// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import (
	"encoding/json"
	"fmt"
	"maps"
	"strconv"
)

// Event is a browser event as the client sent it: the wire name of the
// handler, and the values the element carried in its phx-value attributes.
type Event struct {
	// Name is the wire name the client sent, the one live.On put into the
	// statics.
	Name string

	values map[string]string
}

// NewEvent builds an event by hand, for a test that drives a handler
// without a client.
func NewEvent(name string, values map[string]string) Event {
	return Event{Name: name, values: maps.Clone(values)}
}

// Value returns the named value and whether the client sent it.
func (e Event) Value(key string) (string, bool) {
	v, ok := e.values[key]
	return v, ok
}

// decodeEvent reads an event frame's payload: the name under "event", and
// the phx-value attributes as the object under "value". The client sends
// attribute values as strings; a number or a boolean, which a JavaScript
// hook can push, is kept as the text it was written as. A value that is
// not an object carries nothing, which is what a form sends.
func decodeEvent(payload []byte) (Event, error) {
	var body struct {
		Event string          `json:"event"`
		Value json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal(payload, &body); err != nil {
		return Event{}, fmt.Errorf("event payload: %w", err)
	}
	e := Event{Name: body.Event, values: map[string]string{}}
	if len(body.Value) == 0 || body.Value[0] != '{' {
		return e, nil
	}
	var raw map[string]any
	if err := json.Unmarshal(body.Value, &raw); err != nil {
		return Event{}, fmt.Errorf("event value: %w", err)
	}
	for k, v := range raw {
		switch v := v.(type) {
		case string:
			e.values[k] = v
		case float64:
			e.values[k] = strconv.FormatFloat(v, 'f', -1, 64)
		case bool:
			e.values[k] = strconv.FormatBool(v)
		default:
			e.values[k] = fmt.Sprint(v)
		}
	}
	return e, nil
}
