package info

import (
	"slices"

	"github.com/bilus/bennu"
)

// Path lists the steps from a template's state to one of its parts.
//
//	&b.Left    one step, to the field Left
type Path struct {
	steps []Step
}

// Step leads from a value to one part of it. FieldStep is the only kind.
type Step interface {
	// extend returns ctx moved by this step. It reports false when the
	// step's value exists only at run time.
	extend(ctx bennu.Ctx) (bennu.Ctx, bool)
}

// FieldStep leads to a field of a struct.
type FieldStep struct {
	name string
}

// NewPath returns a path that takes the steps in the given order.
func NewPath(steps ...Step) Path {
	return Path{steps: slices.Clone(steps)}
}

// NewFieldStep returns the step to the field called name.
func NewFieldStep(name string) FieldStep {
	return FieldStep{name: name}
}

// Steps returns the steps in order, starting at the state.
func (p Path) Steps() []Step {
	return slices.Clone(p.steps)
}

// ID returns the path's component id; false if a step exists only at run
// time.
//
//	Left, then Inner    Left.Inner
func (p Path) ID() (bennu.ComponentID, bool) {
	ctx := bennu.Ctx{}
	for _, s := range p.steps {
		next, ok := s.extend(ctx)
		if !ok {
			return bennu.ComponentID{}, false
		}
		ctx = next
	}
	return ctx.ID(), true
}

// Name returns the field's name.
func (s FieldStep) Name() string {
	return s.name
}

func (s FieldStep) extend(ctx bennu.Ctx) (bennu.Ctx, bool) {
	return ctx.WithField(s.name), true
}
