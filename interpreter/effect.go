// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import "github.com/bilus/live-templ/tree"

// Effect is what a message produced in the process.
type Effect interface {
	// Accept calls the visitor's method for the effect's kind.
	Accept(v effectVisitor)
	isEffect()
}

// effectVisitor has a method per kind of effect.
type effectVisitor interface {
	VisitRender(r Render)
	VisitMorph(m Morph)
	VisitCrash(c Crash)
	VisitAck(a Ack)
	VisitPush(p Push)
	VisitCast(c Cast)
}

// Render is the page's tree, a join's effect.
type Render struct{ Tree *tree.Tree }

// Morph is what an event changed: the slots, or the whole tree.
type Morph struct{ Change tree.Change }

// Crash is the process's end, with its crash report.
type Crash struct{ Report CrashReport }

// Ack is an ok reply with an empty response.
type Ack struct{}

// Push is an event sent to the client without a request.
type Push struct {
	Event   string
	Payload any
}

// Cast is a message to the process at a topic of the same connection.
type Cast struct {
	To      string
	Payload any
}

func NewRender(t *tree.Tree) Render { return Render{Tree: t} }

func NewMorph(c tree.Change) Morph { return Morph{Change: c} }

func NewCrash(r CrashReport) Crash { return Crash{Report: r} }

func NewAck() Ack { return Ack{} }

func NewPush(event string, payload any) Push { return Push{Event: event, Payload: payload} }

func NewCast(to string, payload any) Cast { return Cast{To: to, Payload: payload} }

func (r Render) Accept(v effectVisitor) { v.VisitRender(r) }

func (m Morph) Accept(v effectVisitor) { v.VisitMorph(m) }

func (c Crash) Accept(v effectVisitor) { v.VisitCrash(c) }

func (a Ack) Accept(v effectVisitor) { v.VisitAck(a) }

func (p Push) Accept(v effectVisitor) { v.VisitPush(p) }

func (c Cast) Accept(v effectVisitor) { v.VisitCast(c) }

func (Render) isEffect() {}
func (Morph) isEffect()  {}
func (Crash) isEffect()  {}
func (Ack) isEffect()    {}
func (Push) isEffect()   {}
func (Cast) isEffect()   {}
