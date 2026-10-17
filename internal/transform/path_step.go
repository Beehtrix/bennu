// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform

import (
	"strconv"
	"strings"
)

// pathStep is one step of a row's path, written as a With call.
type pathStep struct {
	mark byte   // '.' a field, '(' a method, '[' a key
	name string // the field's or method's name, or the key's variable
}

func newPathStep(mark byte, name string) pathStep { return pathStep{mark: mark, name: name} }

// goSource returns the With call that adds the step to an lv.
func (s pathStep) goSource() string {
	switch s.mark {
	case '[':
		return ".WithKey(" + s.name + ")"
	case '(':
		return ".WithCall(" + strconv.Quote(s.name) + ")"
	}
	return ".WithField(" + strconv.Quote(s.name) + ")"
}

// staticText writes the steps as text, with each key left empty.
func staticText(steps []pathStep) string {
	var b strings.Builder
	for i, s := range steps {
		switch {
		case s.mark == '[':
			b.WriteString("[]")
		case i > 0:
			b.WriteByte('.')
			b.WriteString(s.name)
		default:
			b.WriteString(s.name)
		}
		if s.mark == '(' {
			b.WriteString("()")
		}
	}
	return b.String()
}

// fieldSteps returns a dotted field path as field steps, none for "".
func fieldSteps(path string) []pathStep {
	if path == "" {
		return nil
	}
	var steps []pathStep
	for name := range strings.SplitSeq(path, ".") {
		steps = append(steps, newPathStep('.', name))
	}
	return steps
}

// withSteps returns lv with a With call for each step.
func withSteps(lv string, steps []pathStep) string {
	var b strings.Builder
	b.WriteString(lv)
	for _, s := range steps {
		b.WriteString(s.goSource())
	}
	return b.String()
}
