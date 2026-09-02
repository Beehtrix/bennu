// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package interpreter encapsulates the generic behaviour of a processes behind
// a live page connection.
package interpreter

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"runtime/debug"

	"github.com/bilus/live-templ/channel"
	"github.com/bilus/live-templ/message"
	"github.com/bilus/live-templ/tree"
)

// Page is a live page definition, stateless and shared by every process
// on its route. Mount builds a fresh state over the run's Ctx; View
// renders a state's tree; HandleEvent returns the state for the next
// render.
type Page interface {
	Mount(lv Ctx) (any, error)
	View(lv Ctx, state any) (*tree.Tree, error)
	HandleEvent(lv Ctx, state any, name string) (any, error)
}

const liveviewVersion = "1.2.8"

// Interpreter evaluates a live page process's messages. Handle runs serially,
// one message at a time; a dead interpreter ignores everything.
type Interpreter struct {
	page Page
	// ctx is the process's context. crash and Close cancel it, so a
	// handler can stop its I/O when the process ends.
	ctx    context.Context
	cancel context.CancelFunc
	// lv is built at the join over ctx and reused by every event.
	lv      Ctx
	state   any
	tree    *tree.Tree
	joinRef string
}

// New creates a new [Interpreter].
func New(p Page) *Interpreter {
	ctx, cancel := context.WithCancel(context.Background())
	return &Interpreter{page: p, ctx: ctx, cancel: cancel}
}

// Handle consumes one message and returns the frames to write, plus
// whether the process is now dead: crashed, or closed.
func (s *Interpreter) Handle(m message.Msg) ([]channel.Frame, bool) {
	if s.dead() {
		return nil, true
	}
	switch m := m.(type) {
	case message.Join:
		return s.join(m), s.dead()
	case message.ClientEvent:
		return s.event(m), s.dead()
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
		u, err := url.Parse(j.URL)
		if err != nil {
			return fmt.Errorf("token url %q: %w", j.URL, err)
		}
		if err := checkClientURL(u, j.ClientURL); err != nil {
			return err
		}
		// The token carries no session yet, so a join sees an empty one.
		s.lv = NewCtx(s.ctx, j.PageID, u, nil, true)
		state, err := s.page.Mount(s.lv)
		if err != nil {
			return err
		}
		s.state = state
		t, err := s.page.View(s.lv, state)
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

// checkClientURL compares the URL the client joined with against the
// token's. The token's is signed and the client's is not, so the two must
// agree before anything runs.
func checkClientURL(token *url.URL, client string) error {
	c, err := url.Parse(client)
	if err != nil {
		return fmt.Errorf("join url %q: %w", client, err)
	}
	if c.RequestURI() != token.RequestURI() {
		return fmt.Errorf("join url %q does not match the token's %q", c.RequestURI(), token.RequestURI())
	}
	return nil
}

// crash logs the reason, cancels the process's context, and pushes
// phx_error on the topic.
func (s *Interpreter) crash(topic, during string, err error) []channel.Frame {
	log.Printf("interpreter: %s on %s crashed the process: %v", during, topic, err)
	s.cancel()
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

// Close ends the process from any goroutine: its context is cancelled, so
// a running handler can stop its I/O, and every later message is ignored.
// Closing twice is harmless.
func (s *Interpreter) Close() { s.cancel() }

// dead reports whether the process has ended, by a crash or by Close.
func (s *Interpreter) dead() bool { return s.ctx.Err() != nil }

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
		state, err := s.page.HandleEvent(s.lv, s.state, body.Event)
		if err != nil {
			return err
		}
		s.state = state
		next, err := s.page.View(s.lv, state)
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
