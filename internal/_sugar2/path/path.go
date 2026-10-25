// Package path represents state access paths from a template's state to the object named by an id.
package path

import "strings"

// Path lists the steps of a state access path in order, from the state to an object.
type Path []Step

// Step represents a single path step as a With call.
type Step struct {
	kind stepKind
	name string // the field or method name, or the variable holding the key
}

// stepKind identifies the kind of path step.
type stepKind int

const (
	fieldStep  stepKind = iota // a field represented by WithField
	methodStep                 // a method call with no arguments, represented by WithCall
	keyStep                    // a row key represented by WithKey
)

// Field creates a path step through a field.
func Field(name string) Step { return Step{kind: fieldStep, name: name} }

// Method creates a path step through a method call with no arguments.
func Method(name string) Step { return Step{kind: methodStep, name: name} }

// Key creates a path step through the row key stored in the variable.
func Key(variable string) Step { return Step{kind: keyStep, name: variable} }

// Fields builds a path through the named fields in order, or no path if no names are given.
func Fields(names ...string) Path {
	var p Path
	for _, name := range names {
		p = append(p, Field(name))
	}
	return p
}

// String writes the id's static path with empty keys, as in Items[].Owner.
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
