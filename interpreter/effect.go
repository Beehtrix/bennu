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

// NewCrashOf creates a Crash whose report holds phase and err's text, with no frames.
func NewCrashOf(phase string, err error) Crash {
	return NewCrash(CrashReport{Phase: phase, Message: err.Error()})
}

// NewInternalCrash builds a Crash with PhaseInternal and err's text.
// The phase identifies a library panic outside the view's code.
func NewInternalCrash(err error) Crash { return NewCrashOf(PhaseInternal, err) }

func NewCast(to string, payload any) Cast { return Cast{To: to, Payload: payload} }

func (r Render) Accept(v effectVisitor) { v.VisitRender(r) }

func (m Morph) Accept(v effectVisitor) { v.VisitMorph(m) }

func (c Crash) Accept(v effectVisitor) { v.VisitCrash(c) }

func (c Cast) Accept(v effectVisitor) { v.VisitCast(c) }

func (Render) isEffect() {}
func (Morph) isEffect()  {}
func (Crash) isEffect()  {}
func (Cast) isEffect()   {}
