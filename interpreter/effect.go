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
}

// Render is the page's tree, a join's effect.
type Render struct{ Tree *tree.Tree }

// Morph is what an event changed: the slots, or the whole tree.
type Morph struct{ Change tree.Change }

// Crash is the process's end.
type Crash struct{}

func NewRender(t *tree.Tree) Render { return Render{Tree: t} }

func NewMorph(c tree.Change) Morph { return Morph{Change: c} }

func (r Render) Accept(v effectVisitor) { v.VisitRender(r) }

func (m Morph) Accept(v effectVisitor) { v.VisitMorph(m) }

func (c Crash) Accept(v effectVisitor) { v.VisitCrash(c) }

func (Render) isEffect() {}
func (Morph) isEffect()  {}
func (Crash) isEffect()  {}
