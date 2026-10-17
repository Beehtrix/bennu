// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package interpreter encapsulates the generic behaviour of a processes behind
// a live page connection.
package interpreter

import (
	"context"
	"fmt"
	"log"
	"net/url"

	"github.com/bilus/bennu/internal/effect"
	"github.com/bilus/bennu/internal/event"
	"github.com/bilus/bennu/internal/livectx"
	"github.com/bilus/bennu/internal/tree"
)

// View defines the callbacks shared by a view's processes.
// Mount creates each process's state, and Render builds its tree.
// HandleClientEvent and HandleServerEvent return the state to render
// after handling a browser event or a server event, respectively.
type View interface {
	Mount(lv livectx.Ctx) (any, error)
	Render(lv livectx.Ctx, state any) (*tree.Tree, error)
	HandleClientEvent(lv livectx.Ctx, state any, e event.ClientEvent) (any, error)
	HandleServerEvent(lv livectx.Ctx, state any, e event.ServerEvent) (any, error)
}

// Interpreter handles messages for one live view process. Calls to Handle
// must be serial; once the process ends, it ignores further messages.
type Interpreter struct {
	view View
	// ctx is the process's context. crash and Close cancel it, so a
	// handler can stop its I/O when the process ends.
	ctx    context.Context
	cancel context.CancelFunc
	// lv is built at the join over ctx and reused by every event.
	lv    livectx.Ctx
	state any
	tree  *tree.Tree
}

// New creates an [Interpreter] for v.
func New(v View) *Interpreter {
	ctx, cancel := context.WithCancel(context.Background())
	return &Interpreter{view: v, ctx: ctx, cancel: cancel}
}

// Handle processes m and returns its effects, along with a flag indicating
// whether the process has ended.
func (s *Interpreter) Handle(m event.Event) (effects []effect.Effect, ended bool) {
	if s.dead() {
		return nil, true
	}
	defer func() {
		if r := recover(); r != nil {
			effects, ended = s.withWarnings(s.crash(PhaseMessage, m, effect.NewPanicked(r))), true
		}
	}()
	switch m := m.(type) {
	case event.Join:
		return s.withWarnings(s.join(m)), s.dead()
	case event.ClientEvent:
		return s.withWarnings(s.handle(PhaseClientEvent, m, func(state any) (any, error) {
			return s.view.HandleClientEvent(s.lv, state, m)
		})), s.dead()
	case event.ServerEvent:
		return s.withWarnings(s.handle(PhaseServerEvent, m, func(state any) (any, error) {
			return s.view.HandleServerEvent(s.lv, state, m)
		})), s.dead()
	case event.Failure:
		return s.withWarnings(s.crash(m.Phase, m, m.Err)), true
	default:
		log.Printf("interpreter: unknown message %T", m)
		return nil, false
	}
}

// join mounts the connected view and returns its rendered tree.
func (s *Interpreter) join(j event.Join) []effect.Effect {
	var effects []effect.Effect
	err := guard(func() error {
		u, err := url.Parse(j.URL)
		if err != nil {
			return fmt.Errorf("token url %q: %w", j.URL, err)
		}
		if err := checkClientURL(u, j.ClientURL); err != nil {
			return err
		}
		s.lv = livectx.New(s.ctx, j.View, u, j.Session, true)
		state, err := s.view.Mount(s.lv)
		if err != nil {
			return err
		}
		s.state = state
		t, err := render(s.view, s.lv, state)
		if err != nil {
			return err
		}
		s.tree = t
		effects = append(effects, effect.NewRender(t))
		return nil
	})
	if err != nil {
		return s.crash(PhaseJoin, j, err)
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

// Crash phases identify the operation that failed.
const (
	PhaseJoin        = "join"
	PhaseClientEvent = "client event"
	PhaseServerEvent = "server event"
	PhaseDeadRender  = "dead render"
	PhaseMessage     = "message"  // panic outside a guarded handler
	PhaseInternal    = "internal" // library panic outside the view's code
)

// crash logs the error and any panic stack, cancels the process context,
// and returns a Crash effect containing the report.
func (s *Interpreter) crash(during string, m event.Event, err error) []effect.Effect {
	log.Printf("interpreter: %s crashed the process: %v%s", during, err, effect.StackText(err))
	s.cancel()
	return []effect.Effect{effect.NewCrash(newCrashReport(during, m, err, s.state))}
}

// guard calls f and turns a recovered panic into an error with a stack.
func guard(f func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = effect.NewPanicked(r)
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

// handle runs an event handler and renders its returned state.
// It compares the new tree with the previous tree and returns a Morph
// effect. A handler or render error, including a recovered panic,
// ends the process with a crash report for the given phase.
func (s *Interpreter) handle(during string, m event.Event, handler func(state any) (any, error)) []effect.Effect {
	var effects []effect.Effect
	err := guard(func() error {
		state, err := handler(s.state)
		if err != nil {
			return err
		}
		s.state = state
		next, err := render(s.view, s.lv, state)
		if err != nil {
			return err
		}
		change, _ := tree.Compare(s.tree, next)
		s.tree = next
		effects = append(effects, effect.NewMorph(change))
		return nil
	})
	if err != nil {
		return s.crash(during, m, err)
	}
	return effects
}

// render clears targets, calls v.Render and prefixes its errors with "render:".
// It rejects a nil tree with an error naming the state's type before any tree visitor dereferences it.
func render(v View, lv livectx.Ctx, state any) (*tree.Tree, error) {
	livectx.ResetRender(lv)
	t, err := v.Render(lv, state)
	if err == nil {
		err = livectx.RenderError(lv)
	}
	if err != nil {
		return nil, fmt.Errorf("render: %w", err)
	}
	if t == nil {
		return nil, fmt.Errorf("render: Render returned a nil tree with no error, for state %T", state)
	}
	return t, nil
}
