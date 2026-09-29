// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package interpreter encapsulates the generic behaviour of a processes behind
// a live page connection.
package interpreter

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"runtime/debug"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/tree"
)

// View is a view's definition, stateless and shared by every process of
// the view. Mount builds a fresh state over the process's Ctx; Render
// renders a state's tree; HandleEvent and HandleInfo return the state for
// the next render, after a client event and after a server event.
type View interface {
	Mount(lv Ctx) (any, error)
	Render(lv Ctx, state any) (*tree.Tree, error)
	HandleEvent(lv Ctx, state any, e component.Event) (any, error)
	HandleInfo(lv Ctx, state any, e ServerEvent) (any, error)
}

// Interpreter evaluates a live page process's messages. Handle runs serially,
// one message at a time; a dead interpreter ignores everything.
type Interpreter struct {
	view View
	// warnTo is the topic of the process that gets the page's warnings, or "".
	warnTo string
	// ctx is the process's context. crash and Close cancel it, so a
	// handler can stop its I/O when the process ends.
	ctx    context.Context
	cancel context.CancelFunc
	// lv is built at the join over ctx and reused by every event.
	lv    Ctx
	state any
	tree  *tree.Tree
}

// New creates a new [Interpreter] with the options.
func New(v View, opts ...Option) *Interpreter {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Interpreter{view: v, ctx: ctx, cancel: cancel}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Handle runs one message and returns its effects and whether the process
// has ended.
func (s *Interpreter) Handle(m Msg) (effects []Effect, ended bool) {
	if s.dead() {
		return nil, true
	}
	defer func() {
		if r := recover(); r != nil {
			effects, ended = s.withWarnings(s.crash("message", m, fmt.Errorf("panic: %v\n%s", r, debug.Stack()))), true
		}
	}()
	switch m := m.(type) {
	case Join:
		return s.withWarnings(s.join(m)), s.dead()
	case ClientEvent:
		return s.withWarnings(s.event(m)), s.dead()
	case ServerEvent:
		return s.withWarnings(s.info(m)), s.dead()
	default:
		log.Printf("interpreter: unknown message %T", m)
		return nil, false
	}
}

// join runs the connected mount and replies with the rendered tree.
func (s *Interpreter) join(j Join) []Effect {
	var effects []Effect
	err := guard(func() error {
		u, err := url.Parse(j.URL)
		if err != nil {
			return fmt.Errorf("token url %q: %w", j.URL, err)
		}
		if err := checkClientURL(u, j.ClientURL); err != nil {
			return err
		}
		s.lv = NewCtx(s.ctx, j.View, u, j.Session, true)
		state, err := s.view.Mount(s.lv)
		if err != nil {
			return err
		}
		s.state = state
		t, err := s.view.Render(s.lv, state)
		if err != nil {
			return err
		}
		s.tree = t
		effects = append(effects, NewRender(t))
		return nil
	})
	if err != nil {
		return s.crash("join", j, err)
	}
	return effects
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

// crash logs the reason, cancels the process's context, and replies with
// a Crash.
func (s *Interpreter) crash(during string, m Msg, err error) []Effect {
	log.Printf("interpreter: %s crashed the process: %v", during, err)
	s.cancel()
	// HOLE(5): record the phase, the event's name and values, the error's text, the stack frames of a panic and the state
	return []Effect{NewCrash(CrashReport{})}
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

// event runs the handler the event names and replies with the changed slots.
func (s *Interpreter) event(m ClientEvent) []Effect {
	var effects []Effect
	err := guard(func() error {
		state, err := s.view.HandleEvent(s.lv, s.state, m.Event)
		if err != nil {
			return err
		}
		s.state = state
		next, err := s.view.Render(s.lv, state)
		if err != nil {
			return err
		}
		change, _ := tree.Compare(s.tree, next)
		s.tree = next
		effects = append(effects, NewMorph(change))
		return nil
	})
	if err != nil {
		return s.crash("event", m, err)
	}
	return effects
}

// info runs the view's handler of a server event and replies with the
// changed slots.
func (s *Interpreter) info(m ServerEvent) []Effect {
	var effects []Effect
	err := guard(func() error {
		state, err := s.view.HandleInfo(s.lv, s.state, m)
		if err != nil {
			return err
		}
		s.state = state
		next, err := s.view.Render(s.lv, state)
		if err != nil {
			return err
		}
		change, _ := tree.Compare(s.tree, next)
		s.tree = next
		effects = append(effects, NewMorph(change))
		return nil
	})
	if err != nil {
		return s.crash("info", m, err)
	}
	return effects
}
