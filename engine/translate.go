// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package engine

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/form"
	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/message"
	"github.com/bilus/live-templ/wire"
)

// messageOf reads an event frame into the message its topic's process gets.
func messageOf(f wire.Frame) (message.Message, error) {
	var body struct {
		Event string          `json:"event"`
		Value json.RawMessage `json:"value"`
		Meta  map[string]any  `json:"meta"`
	}
	if err := json.Unmarshal(f.Payload, &body); err != nil {
		return message.Message{}, fmt.Errorf("event payload: %w", err)
	}
	values := map[string]string{}
	switch {
	case len(body.Value) > 0 && body.Value[0] == '{':
		var raw map[string]any
		if err := json.Unmarshal(body.Value, &raw); err != nil {
			return message.Message{}, fmt.Errorf("event value: %w", err)
		}
		for k, v := range raw {
			values[k] = valueText(v)
		}
	case len(body.Value) > 0 && body.Value[0] == '"':
		var encoded string
		if err := json.Unmarshal(body.Value, &encoded); err != nil {
			return message.Message{}, fmt.Errorf("event value: %w", err)
		}
		sent, err := form.Values(encoded)
		if err != nil {
			return message.Message{}, err
		}
		values = sent
	}
	for k, v := range body.Meta {
		values[k] = valueText(v)
	}
	method, err := component.ParseMethod(body.Event)
	if err != nil {
		return message.Message{}, err
	}
	return message.NewMessage(f.Topic, f.JoinRef, f.Ref, interpreter.NewClientEvent(component.NewEvent(method, values))), nil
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

// framesOf turns a process's reply into the frames to write, in order.
func framesOf(r message.Reply) ([]wire.Frame, error) {
	t := newTranslator(wire.Frame{JoinRef: r.JoinRef, Ref: r.Ref, Topic: r.Topic})
	for _, e := range r.Effects {
		e.Accept(t)
	}
	return t.frames, t.err
}

// translator is the visitor collecting a reply's frames, keeping the
// first error.
type translator struct {
	request wire.Frame
	frames  []wire.Frame
	err     error
}

func newTranslator(request wire.Frame) *translator { return &translator{request: request} }

// add appends a frame, unless an earlier output failed.
func (t *translator) add(f wire.Frame) {
	if t.err == nil {
		t.frames = append(t.frames, f)
	}
}

func (t *translator) VisitRender(r interpreter.Render) {
	rendered, err := wire.Rendered(r.Tree)
	if err != nil {
		t.err = err
		return
	}
	t.add(wire.Reply(t.request, fmt.Appendf(nil, `{"rendered":%s,"liveview_version":%q}`, rendered, liveviewVersion)))
}

func (t *translator) VisitMorph(m interpreter.Morph) {
	diff, err := wire.Diff(m.Change)
	if err != nil {
		t.err = err
		return
	}
	if t.request.Ref == "" {
		// Without a request ref, send the change as a diff push.
		t.add(wire.Push(t.request.Topic, t.request.JoinRef, "diff", diff))
		return
	}
	t.add(wire.Reply(t.request, fmt.Appendf(nil, `{"diff":%s}`, diff)))
}

func (t *translator) VisitCrash(c interpreter.Crash) {
	if c.Report.Phase == interpreter.PhaseJoin {
		// A failed join receives an error reply with the reason.
		t.add(wire.ErrorReply(t.request, "join crashed"))
		return
	}
	t.add(wire.Crashed(t.request.Topic, t.request.JoinRef))
}

// VisitCast leaves frame delivery to the native engine's process routing.
func (t *translator) VisitCast(interpreter.Cast) {}
