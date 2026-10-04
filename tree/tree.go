// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package tree contains the types and functions for manipulating the result of
// rendering a template to a tree.
package tree

import (
	"fmt"
	"html"
	"iter"
	"slices"
)

// Tree holds the results of rendering a template: the statics and the dynamic
// values in the slots between them.
// Dyn is a slot's value: Markup, or a nested Tree.
type Dyn interface {
	// Accept calls the visitor's method for the value's kind.
	Accept(v visitor)
	dyn()
}

// visitor has a method per kind of slot value.
type visitor interface {
	VisitMarkup(m Markup)
	VisitTree(t *Tree)
	VisitList(l *List)
}

// Markup is a slot holding escaped markup.
type Markup string

func (m Markup) Accept(v visitor) { v.VisitMarkup(m) }

func (Markup) dyn() {}

// Text is the slot for a template's expression, escaped the way templ
// escapes one.
func Text[T stringable](v T) Markup {
	if s, ok := any(v).(string); ok {
		return Markup(html.EscapeString(s)) // strings need escaping, not formatting
	}
	return Markup(html.EscapeString(fmt.Sprint(v)))
}

// stringable is the types templ writes as text: numbers, strings and
// booleans, and the types built on them.
type stringable interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 | ~complex64 | ~complex128 |
		~string | ~bool
}

// Raw is the slot for markup a caller escaped itself.
func Raw(s string) Markup { return Markup(s) }

// If is the slot for a boolean attribute: s when the condition holds,
// nothing otherwise.
func If(cond bool, s string) Markup {
	if cond {
		return Markup(s)
	}
	return ""
}

type Tree struct {
	statics []string // shared statics; a tree never changes them
	dyns    []Dyn
	root    bool // the tree is a row's one element, tracked by the client
}

// New creates a new [Tree] with len(statics)-1 dynamic slots, each
// holding empty markup.
func New(statics []string) *Tree {
	dyns := make([]Dyn, len(statics)-1)
	for i := range dyns {
		dyns[i] = Markup("")
	}
	return &Tree{statics: statics, dyns: dyns}
}

// NewRoot creates a tree marked as a row's one element.
func NewRoot(statics []string) *Tree {
	t := New(statics)
	t.root = true
	return t
}

// Statics returns the statics shared with the template.
func (t *Tree) Statics() []string { return t.statics }

// Dyns yields slot indexes and values in order.
func (t *Tree) Dyns() iter.Seq2[int, Dyn] { return slices.All(t.dyns) }

// Root reports whether the tree is marked as a row's one element.
func (t *Tree) Root() bool { return t.root }

// Set stores markup, non-nil trees or lists, and substitutes empty markup for anything else.
func (t *Tree) Set(i int, v Dyn) {
	switch d := v.(type) {
	case Markup:
	case *Tree:
		if d == nil {
			v = Markup("")
		}
	case *List:
		if d == nil {
			v = Markup("")
		}
	default:
		v = Markup("")
	}
	t.dyns[i] = v
}

func (t *Tree) Accept(v visitor) { v.VisitTree(t) }

func (*Tree) dyn() {}
