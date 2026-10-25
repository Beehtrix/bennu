// Package path holds state access paths, the routes from a template's state to the object an id names.
package path

import "strings"

// Path is a state access path: the steps from the state to an object, in order.
type Path []Step

// Step is one step of a path, written as a With call.
type Step struct {
	kind stepKind
	name string // the field's or method's name, or the key's variable
}

// stepKind tells the kinds of step apart.
type stepKind int

const (
	fieldStep  stepKind = iota // a field, written as WithField
	methodStep                 // a method called without arguments, written as WithCall
	keyStep                    // a row's key, written as WithKey
)

// Field returns the step through a field.
func Field(name string) Step { return Step{kind: fieldStep, name: name} }

// Method returns the step through a method called without arguments.
func Method(name string) Step { return Step{kind: methodStep, name: name} }

// Key returns the step through a row's key, held by the variable.
func Key(variable string) Step { return Step{kind: keyStep, name: variable} }

// Fields returns the path through the named fields, in order; none for no names.
func Fields(names ...string) Path {
	var p Path
	for _, name := range names {
		p = append(p, Field(name))
	}
	return p
}

// String writes the path with each key left empty, the id's static form: Items[].Owner.
func (p Path) String() string {
	var b strings.Builder
	for i, s := range p {
		switch {
		case s.kind == keyStep:
			b.WriteString("[]")
		case i > 0:
			b.WriteByte('.')
			b.WriteString(s.name)
		default:
			b.WriteString(s.name)
		}
		if s.kind == methodStep {
			b.WriteString("()")
		}
	}
	return b.String()
}
