// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package interpreter encapsulates the generic behaviour of a processes behind
// a live page connection.
package interpreter

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"runtime/debug"

	"github.com/bilus/live-templ/channel"
	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/message"
	"github.com/bilus/live-templ/tree"
)

// Page is a live page definition, stateless and shared by every process
// on its route. Mount builds a fresh state over url, the dead render's
// URL; View pairs a state with its component; HandleEvent returns the
// state for the next render.
type Page interface {
	Mount(ctx context.Context, url string) (any, error)
	View(state any) component.Component
	HandleEvent(state any, name string) (any, error)
}

const liveviewVersion = "1.2.8"

// Interpreter evaluates one page process's messages. Handle runs serially,
// one message at a time; a dead interpreter ignores everything.
type Interpreter struct {
	page    Page
	state   any
	tree    *tree.Tree
	joinRef string
	dead    bool
}

// New builds the interpreter over one page definition.
func New(p Page) *Interpreter { return &Interpreter{page: p} }

// Handle consumes one message and returns the frames to write, plus
// whether the interpreter is now dead.
func (s *Interpreter) Handle(m message.Msg) ([]channel.Frame, bool) {
	if s.dead {
		return nil, true
	}
	switch m := m.(type) {
	case message.Join:
		return s.join(m), s.dead
	case message.ClientEvent:
		return s.event(m), s.dead
	default:
		log.Printf("interpreter: unknown message %T", m)
		return nil, false
	}
}

// join runs the connected mount and replies {rendered, liveview_version}.
func (s *Interpreter) join(j message.Join) []channel.Frame {
	s.joinRef = j.JoinRef
	f := channel.Frame{JoinRef: j.JoinRef, Ref: j.Ref, Topic: j.Topic, Event: "phx_join"}
	var out []channel.Frame
	err := guard(func() error {
		state, err := s.page.Mount(context.Background(), j.URL)
		if err != nil {
			return err
		}
		s.state = state
		t, err := s.page.View(state).RenderTree(context.Background())
		if err != nil {
			return err
		}
		s.tree = t
		wire, err := t.MarshalJSON()
		if err != nil {
			return err
		}
		out = append(out, channel.Reply(f, fmt.Appendf(nil, `{"rendered":%s,"liveview_version":%q}`, wire, liveviewVersion)))
		return nil
	})
	if err != nil {
		return s.crash(j.Topic, "join", err)
	}
	return out
}

// crash logs the reason, goes dead, and pushes phx_error on the topic.
func (s *Interpreter) crash(topic, during string, err error) []channel.Frame {
	log.Printf("interpreter: %s on %s crashed the process: %v", during, topic, err)
	s.dead = true
	return []channel.Frame{{JoinRef: s.joinRef, Topic: topic, Event: "phx_error"}}
}

// guard runs f and converts a panic into an error with its stack.
func guard(f func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v\n%s", r, debug.Stack())
		}
	}()
	return f()
}

// event runs the named handler and answers with the slots whose values changed.
func (s *Interpreter) event(m message.ClientEvent) []channel.Frame {
	f := channel.Frame{JoinRef: m.JoinRef, Ref: m.Ref, Topic: m.Topic, Event: "event", Payload: m.Payload}
	var out []channel.Frame
	err := guard(func() error {
		var body struct {
			Event string `json:"event"`
		}
		if err := json.Unmarshal(m.Payload, &body); err != nil {
			return fmt.Errorf("event payload: %w", err)
		}
		state, err := s.page.HandleEvent(s.state, body.Event)
		if err != nil {
			return err
		}
		s.state = state
		next, err := s.page.View(state).RenderTree(context.Background())
		if err != nil {
			return err
		}
		d, err := tree.Compare(s.tree, next)
		if err != nil {
			return err
		}
		s.tree = next
		wire, err := d.MarshalJSON()
		if err != nil {
			return err
		}
		out = append(out, channel.Reply(f, fmt.Appendf(nil, `{"diff":%s}`, wire)))
		return nil
	})
	if err != nil {
		return s.crash(m.Topic, "event", err)
	}
	return out
}
