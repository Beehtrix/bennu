package main

import (
	"encoding/json"
	"fmt"

	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/wire"
)

// process answers the frames of a live page's topic, like live's socket loop.
type process struct {
	page interpreter.Page
	ip   *interpreter.Interpreter
}

// newProcess creates the process of a page, before its join.
func newProcess(page interpreter.Page) *process {
	return &process{page: page}
}

// handle answers a frame's JSON text with the reply frames' JSON text.
func (p *process) handle(text string) (string, error) {
	var f wire.Frame
	if err := json.Unmarshal([]byte(text), &f); err != nil {
		return "", err
	}
	switch f.Event {
	case "phx_join":
		p.close()
		p.ip = interpreter.New(p.page)
	case "phx_leave":
		p.close()
		return marshal([]wire.Frame{wire.Reply(f, json.RawMessage(`{}`))})
	}
	if p.ip == nil {
		return "", fmt.Errorf("process: %s before a join", f.Event)
	}
	m, err := messageOf(f)
	if err != nil {
		return "", err
	}
	// A dead interpreter returns no effects for later messages.
	effects, _ := p.ip.Handle(m.Msg)
	frames, err := framesOf(f, effects)
	if err != nil {
		return "", err
	}
	return marshal(frames)
}

// close ends the interpreter of the last join, if any.
func (p *process) close() {
	if p.ip != nil {
		p.ip.Close()
		p.ip = nil
	}
}

// marshal returns the JSON text of frames.
func marshal(frames []wire.Frame) (string, error) {
	out, err := json.Marshal(frames)
	if err != nil {
		return "", err
	}
	return string(out), nil
}
