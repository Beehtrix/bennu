package info

import (
	"slices"
	"strings"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
	xslices "github.com/bilus/bennu/pkg/slices"
)

type (
	// Templ marks the FunctionDecl of a template.
	Templ struct{}
	// Func marks the FunctionDecl of a Go function.
	Func struct{}
)

// FunctionDecl describes the declaration of a template or of a Go function.
type FunctionDecl[Kind Templ | Func] struct {
	name     string
	receiver *Param // nil for a function without a receiver
	params   []Param
	generic  bool
	imports  []ImportReference
}

// newTemplDecl returns type-safe FunctionDecl for a template declaration (false
// for a Go function).
func newTemplDecl(d typecheck.FunctionDecl) (FunctionDecl[Templ], bool) {
	if !d.IsTempl {
		var zero FunctionDecl[Templ]
		return zero, false
	}
	return newDecl[Templ](d), true
}

// newFuncDecl returns type-safe FunctionDecl for a Go function's declaration
// (false for a template).
func newFuncDecl(d typecheck.FunctionDecl) (FunctionDecl[Func], bool) {
	if d.IsTempl {
		var zero FunctionDecl[Func]
		return zero, false
	}
	return newDecl[Func](d), true
}

func newDecl[Kind Templ | Func](d typecheck.FunctionDecl) FunctionDecl[Kind] {
	return FunctionDecl[Kind]{
		name:     d.Name,
		receiver: newParamPtr(d.Receiver),
		params:   xslices.Map(d.Params, newParam),
		generic:  d.Generic,
		imports:  xslices.Map(d.Imports, newImportReference),
	}
}

// Name returns the function's name.
func (d FunctionDecl[Kind]) Name() string {
	return d.name
}

// Receiver returns the function's receiver. It reports false for a
// function without one.
func (d FunctionDecl[Kind]) Receiver() (Param, bool) {
	if d.receiver == nil {
		return zeroParam, false
	}
	return *d.receiver, true
}

// Params returns the parameters, one per name.
func (d FunctionDecl[Kind]) Params() []Param {
	return slices.Clone(d.params)
}

// IsGeneric reports type parameters of the function or of its receiver's
// type.
func (d FunctionDecl[Kind]) IsGeneric() bool {
	return d.generic
}

// ParamList returns the parameters as Go writes them, without parentheses.
func (d FunctionDecl[Kind]) ParamList() string {
	parts := make([]string, len(d.params))
	for i, p := range d.params {
		parts[i] = p.String()
	}
	return strings.Join(parts, ", ")
}

// Imports returns the imports that the declaration names, sorted by path.
func (d FunctionDecl[Kind]) Imports() []ImportReference {
	return slices.Clone(d.imports)
}

// Param is one parameter or receiver of a function.
type Param struct {
	name string
	typ  Type
}

func newParam(p typecheck.Param) Param {
	return Param{name: p.Name, typ: newType(p.Type)}
}

var newParamPtr = liftPtr(newParam)

// Name returns the parameter's name, empty for an unnamed one.
func (p Param) Name() string {
	return p.name
}

// Type returns the parameter's type, named as the templ file writes it.
func (p Param) Type() Type {
	return typeOrZero(p.typ)
}

// String returns the parameter as Go writes it, such as "c *Counter".
func (p Param) String() string {
	if p.name == "" {
		return p.Type().String()
	}
	return p.name + " " + p.Type().String()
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

// zeroParam is the result beside false: the declaration has no such parameter.
var zeroParam Param
