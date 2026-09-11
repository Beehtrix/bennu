// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package wire

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/bilus/live-templ/message"
)

// Event reads an event frame into the message its topic's process gets.
func Event(f Frame) (message.Message, error) {
	var body struct {
		Event string          `json:"event"`
		Value json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal(f.Payload, &body); err != nil {
		return message.Message{}, fmt.Errorf("event payload: %w", err)
	}
	values := map[string]string{}
	if len(body.Value) > 0 && body.Value[0] == '{' {
		var raw map[string]any
		if err := json.Unmarshal(body.Value, &raw); err != nil {
			return message.Message{}, fmt.Errorf("event value: %w", err)
		}
		for k, v := range raw {
			values[k] = valueText(v)
		}
	}
	return message.NewMessage(f.Topic, f.JoinRef, f.Ref, message.NewClientEvent(body.Event, values)), nil
}

// valueText is a JSON value as the text it was written as.
func valueText(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	default:
		return fmt.Sprint(v)
	}
}

// liveviewVersion is the client version the join reply names.
const liveviewVersion = "1.2.8"

// Frames turns a process's reply into the frames to write, in order.
func Frames(r message.Reply) ([]Frame, error) {
	t := newTranslator(Frame{JoinRef: r.JoinRef, Ref: r.Ref, Topic: r.Topic})
	for _, e := range r.Effects {
		e.Accept(t)
	}
	return t.frames, t.err
}

// Crashed is the phx_error frame that makes the client rejoin.
func Crashed(topic, joinRef string) Frame {
	return Frame{JoinRef: joinRef, Topic: topic, Event: "phx_error"}
}

// translator is the visitor collecting a reply's frames, keeping the
// first error.
type translator struct {
	request Frame
	frames  []Frame
	err     error
}

func newTranslator(request Frame) *translator { return &translator{request: request} }

// add appends a frame, unless an earlier output failed.
func (t *translator) add(f Frame) {
	if t.err == nil {
		t.frames = append(t.frames, f)
	}
}

func (t *translator) VisitRender(r message.Render) {
	rendered, err := Rendered(r.Tree)
	if err != nil {
		t.err = err
		return
	}
	t.add(Reply(t.request, fmt.Appendf(nil, `{"rendered":%s,"liveview_version":%q}`, rendered, liveviewVersion)))
}

func (t *translator) VisitMorph(m message.Morph) {
	diff, err := Diff(m.Slots)
	if err != nil {
		t.err = err
		return
	}
	t.add(Reply(t.request, fmt.Appendf(nil, `{"diff":%s}`, diff)))
}

func (t *translator) VisitCrash(message.Crash) {
	t.add(Crashed(t.request.Topic, t.request.JoinRef))
}
