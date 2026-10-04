// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import "github.com/bilus/live-templ/tree"

// Effect is what a message produced in the process.
type Effect interface {
	// Accept calls the visitor's method for the effect's kind.
	Accept(v effectVisitor)
	isEffect()
}

// effectVisitor handles each concrete effect type.
type effectVisitor interface {
	VisitRender(r Render)
	VisitMorph(m Morph)
	VisitCrash(c Crash)
	VisitCast(c Cast)
	VisitWarn(w Warn)
}

// Render is the page's tree, a join's effect.
type Render struct{ Tree *tree.Tree }

// Morph is what an event changed: the slots, or the whole tree.
type Morph struct{ Change tree.Change }

// Crash ends a process and reports the failure.
type Crash struct{ Report CrashReport }

// Cast sends a payload to another topic on the same connection.
type Cast struct {
	To      string
	Payload any
}

func NewRender(t *tree.Tree) Render { return Render{Tree: t} }

func NewMorph(c tree.Change) Morph { return Morph{Change: c} }

func NewCrash(r CrashReport) Crash { return Crash{Report: r} }

// NewCrashOf uses describe to build a Crash for phase from err.
// Recovered panics supply frames, and a library panic's stack stays out of the message.
func NewCrashOf(phase string, err error) Crash {
	message, frames := describe(err)
	return NewCrash(CrashReport{Phase: phase, Message: message, Frames: frames})
}

// NewInternalCrash calls NewCrashOf with PhaseInternal, preserving panic frames.
// This phase identifies a library panic outside the view's code.
func NewInternalCrash(err error) Crash { return NewCrashOf(PhaseInternal, err) }

func NewCast(to string, payload any) Cast { return Cast{To: to, Payload: payload} }

func (r Render) Accept(v effectVisitor) { v.VisitRender(r) }

func (m Morph) Accept(v effectVisitor) { v.VisitMorph(m) }

func (c Crash) Accept(v effectVisitor) { v.VisitCrash(c) }

func (c Cast) Accept(v effectVisitor) { v.VisitCast(c) }

func (w Warn) Accept(v effectVisitor) { v.VisitWarn(w) }

func (Render) isEffect() {}
func (Morph) isEffect()  {}
func (Crash) isEffect()  {}
func (Cast) isEffect()   {}

func (Warn) isEffect() {}
