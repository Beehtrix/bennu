// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package effect defines what a process produces from a message.
package effect

import "github.com/bilus/bennu/internal/tree"

// Effect is what a message produced in the process.
type Effect interface {
	// Accept calls the visitor's method for the effect's kind.
	Accept(v Visitor)
	isEffect()
}

// Visitor handles each concrete effect type.
type Visitor interface {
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

// Warn is the effect holding the warnings one message's handling recorded.
type Warn struct{ List []Warning }

// Warning records a Warn message with its attributes and call site.
type Warning struct {
	Message   string
	Attrs     [][2]string // attribute keys and values formatted as text
	Component string      // component ID from the calling Ctx
	Source    string      // Warn caller's file and line
}

func NewRender(t *tree.Tree) Render { return Render{Tree: t} }

func NewMorph(c tree.Change) Morph { return Morph{Change: c} }

func NewCrash(r CrashReport) Crash { return Crash{Report: r} }

// NewCrashOf builds a Crash for phase from err, with no event and no state.
func NewCrashOf(phase string, err error) Crash {
	return NewCrash(NewCrashReport(phase, "", nil, err, ""))
}

func NewCast(to string, payload any) Cast { return Cast{To: to, Payload: payload} }

// NewWarn creates the effect from list.
func NewWarn(list []Warning) Warn { return Warn{List: list} }

// NewWarning assembles a warning from its message and source details.
func NewWarning(message string, attrs [][2]string, component, source string) Warning {
	return Warning{Message: message, Attrs: attrs, Component: component, Source: source}
}

func (r Render) Accept(v Visitor) { v.VisitRender(r) }

func (m Morph) Accept(v Visitor) { v.VisitMorph(m) }

func (c Crash) Accept(v Visitor) { v.VisitCrash(c) }

func (c Cast) Accept(v Visitor) { v.VisitCast(c) }

func (w Warn) Accept(v Visitor) { v.VisitWarn(w) }

func (Render) isEffect() {}
func (Morph) isEffect()  {}
func (Crash) isEffect()  {}
func (Cast) isEffect()   {}

func (Warn) isEffect() {}
