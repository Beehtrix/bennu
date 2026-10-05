// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package wire is what Phoenix's client reads and writes: frames, and the
// rendered tree and diff inside them.
package wire

import (
	"encoding/json"
	"fmt"
)

// Frame is a single socket message. An empty ref is null on the wire: a heartbeat
// has no join_ref, and a server push also no =ref=.
type Frame struct {
	JoinRef string
	Ref     string
	Topic   string
	Event   string
	Payload json.RawMessage
}

// UnmarshalJSON fills the named fields from the JSON array.
func (f *Frame) UnmarshalJSON(b []byte) error {
	var parts [5]json.RawMessage
	if err := json.Unmarshal(b, &parts); err != nil {
		return err
	}
	for i, dst := range []*string{&f.JoinRef, &f.Ref, &f.Topic, &f.Event} {
		if string(parts[i]) == "null" {
			continue
		}
		if err := json.Unmarshal(parts[i], dst); err != nil {
			return err
		}
	}
	f.Payload = parts[4]
	return nil
}

// MarshalJSON encodes the frame as a JSON array: empty refs become nulls, and a
// nil payload becomes the empty object.
func (f Frame) MarshalJSON() ([]byte, error) {
	parts := [5]any{nil, nil, f.Topic, f.Event, f.Payload}
	if f.JoinRef != "" {
		parts[0] = f.JoinRef
	}
	if f.Ref != "" {
		parts[1] = f.Ref
	}
	if f.Payload == nil {
		parts[4] = json.RawMessage("{}")
	}
	return json.Marshal(parts)
}

// Reply wraps a raw response payload in the ok phx_reply envelope, echoing the
// refs and topic of the frame.
func Reply(f Frame, response json.RawMessage) Frame {
	return Frame{
		JoinRef: f.JoinRef,
		Ref:     f.Ref,
		Topic:   f.Topic,
		Event:   "phx_reply",
		Payload: fmt.Appendf(nil, `{"status":"ok","response":%s}`, response),
	}
}

// Crashed is the phx_error frame that makes the client rejoin.
func Crashed(topic, joinRef string) Frame {
	return Frame{JoinRef: joinRef, Topic: topic, Event: "phx_error"}
}

// Push builds an unsolicited event frame with no request reference.
func Push(topic, joinRef, event string, payload json.RawMessage) Frame {
	return Frame{JoinRef: joinRef, Topic: topic, Event: event, Payload: payload}
}

// ErrorReply builds a phx_reply error response containing reason.
func ErrorReply(f Frame, reason string) Frame {
	// Marshaling a string cannot fail, so the error is safe to ignore.
	text, _ := json.Marshal(reason)
	return Frame{
		JoinRef: f.JoinRef,
		Ref:     f.Ref,
		Topic:   f.Topic,
		Event:   "phx_reply",
		Payload: fmt.Appendf(nil, `{"status":"error","response":{"reason":%s}}`, text),
	}
}
