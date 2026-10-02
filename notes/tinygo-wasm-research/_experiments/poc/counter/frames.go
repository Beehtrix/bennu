package main

import (
	"encoding/json"
	"fmt"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/message"
	"github.com/bilus/live-templ/wire"
)

// liveviewVersion is the client version in the join reply.
const liveviewVersion = "1.2.8"

// messageOf reads a join or event frame into a message for the interpreter.
func messageOf(f wire.Frame) (message.Message, error) {
	if f.Event == "phx_join" {
		var body struct {
			URL string `json:"url"`
		}
		if err := json.Unmarshal(f.Payload, &body); err != nil {
			return message.Message{}, fmt.Errorf("join payload: %w", err)
		}
		return message.NewMessage(f.Topic, f.JoinRef, f.Ref, interpreter.Join{
			PageID: "/counter", URL: body.URL, ClientURL: body.URL, Session: map[string]string{},
		}), nil
	}
	var body struct {
		Event string         `json:"event"`
		Value map[string]any `json:"value"`
	}
	if err := json.Unmarshal(f.Payload, &body); err != nil {
		return message.Message{}, fmt.Errorf("event payload: %w", err)
	}
	values := map[string]string{}
	for k, v := range body.Value {
		values[k] = fmt.Sprint(v)
	}
	method, err := component.ParseMethod(body.Event)
	if err != nil {
		return message.Message{}, err
	}
	event := interpreter.NewClientEvent(component.NewEvent(method, values))
	return message.NewMessage(f.Topic, f.JoinRef, f.Ref, event), nil
}

// framesOf returns the reply frames for a request's effects.
func framesOf(request wire.Frame, effects []interpreter.Effect) ([]wire.Frame, error) {
	var frames []wire.Frame
	for _, e := range effects {
		switch e := e.(type) {
		case interpreter.Render:
			rendered, err := wire.Rendered(e.Tree)
			if err != nil {
				return nil, err
			}
			response := fmt.Appendf(nil, `{"rendered":%s,"liveview_version":%q}`, rendered, liveviewVersion)
			frames = append(frames, wire.Reply(request, response))
		case interpreter.Morph:
			diff, err := wire.Diff(e.Change)
			if err != nil {
				return nil, err
			}
			frames = append(frames, wire.Reply(request, fmt.Appendf(nil, `{"diff":%s}`, diff)))
		case interpreter.Crash:
			frames = append(frames, wire.Crashed(request.Topic, request.JoinRef))
		}
	}
	return frames, nil
}
