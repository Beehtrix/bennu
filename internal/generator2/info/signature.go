package info

import (
	"go/types"
	"slices"
	"strings"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
	xslices "github.com/bilus/bennu/pkg/slices"
)

// Signature describes a template's name, receiver and parameters.
type Signature struct {
	name     string
	receiver *Param // nil for a template without a receiver
	params   []Param
	imports  []Import
}

func newSignature(s typecheck.Signature) Signature {
	return Signature{
		name:     s.Name,
		receiver: newParamPtr(s.Receiver),
		params:   xslices.Map(s.Params, newParam),
		imports:  xslices.Map(s.Imports, newImport),
	}
}

// Name returns the template's name.
func (s Signature) Name() string {
	return s.name
}

// Receiver returns the template's receiver. It reports false for a
// template without one.
func (s Signature) Receiver() (Param, bool) {
	if s.receiver == nil {
		return Param{}, false
	}
	return *s.receiver, true
}

// Params returns the parameters, one per name.
func (s Signature) Params() []Param {
	return slices.Clone(s.params)
}

// ParamList returns the parameters as Go writes them, without parentheses.
func (s Signature) ParamList() string {
	parts := make([]string, len(s.params))
	for i, p := range s.params {
		parts[i] = p.String()
	}
	return strings.Join(parts, ", ")
}

// Imports returns the imports that the signature names, sorted by path.
func (s Signature) Imports() []Import {
	return slices.Clone(s.imports)
}

// Param is one parameter or receiver of a template.
type Param struct {
	name       string
	typ        string
	runtimeCtx bool
	pointer    bool
}

func newParam(p typecheck.Param) Param {
	_, pointer := types.Unalias(p.Type).(*types.Pointer)
	return Param{name: p.Name, typ: p.Text, runtimeCtx: isRuntimeCtx(p.Type), pointer: pointer}
}

var newParamPtr = liftPtr(newParam)

// Name returns the parameter's name, empty for an unnamed one.
func (p Param) Name() string {
	return p.name
}

// Type returns the parameter's type as the templ file writes it.
func (p Param) Type() string {
	return p.typ
}

// String returns the parameter as Go writes it, such as "c *Counter".
func (p Param) String() string {
	if p.name == "" {
		return p.typ
	}
	return p.name + " " + p.typ
}

// liftPtr lifts f to pointers. The result gives nil for nil, and
// otherwise a pointer to f's value for the pointer's target.
func liftPtr[T, R any](f func(T) R) func(*T) *R {
	return func(p *T) *R {
		if p == nil {
			return nil
		}
		r := f(*p)
		return &r
	}
}
