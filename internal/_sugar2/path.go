package sugar2

import "strings"

// stepKind distinguishes the kinds of steps in a state access path.
type stepKind int

const (
	fieldStep  stepKind = iota // a field expressed as WithField
	methodStep                 // a method call with no arguments, expressed as WithCall
	keyStep                    // a row key expressed as WithKey
)

// pathStep represents a single step in a state access path as a With call.
type pathStep struct {
	kind stepKind
	name string // the field or method name, or the variable for the key
}

func newPathStep(kind stepKind, name string) pathStep { return pathStep{kind: kind, name: name} }

// fieldSteps converts a dotted field path to field steps, returning none for "".
func fieldSteps(path string) []pathStep {
	if path == "" {
		return nil
	}
	var steps []pathStep
	for name := range strings.SplitSeq(path, ".") {
		steps = append(steps, newPathStep(fieldStep, name))
	}
	return steps
}

// staticText writes the steps as text with empty keys, as in Items[].Owner.
func staticText(steps []pathStep) string {
	var b strings.Builder
	for i, s := range steps {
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
