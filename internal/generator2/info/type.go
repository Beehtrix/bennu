package info

import (
	"go/token"
	"go/types"
	"strings"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
)

// Type describes a Go type.
type Type interface {
	// String returns the type as Go code names it.
	String() string
	// IsRuntimeCtx reports whether the type is the runtime's Ctx, under
	// any name or alias.
	IsRuntimeCtx() bool
	// IsStringer reports whether the type implements fmt.Stringer.
	IsStringer() bool

	isType()
}

// Pointer is a pointer type, under any alias.
type Pointer struct {
	checkedType
}

// Void is the type of a call that returns no value.
type Void struct{}

// NonPointer is a single value's type that is no pointer.
type NonPointer struct {
	checkedType
}

// Elem returns the type that the pointer points to.
func (p Pointer) Elem() Type {
	ptr, ok := types.Unalias(p.checked.Type).(*types.Pointer)
	if !ok {
		return NonPointer{}
	}
	fragment, written := strings.CutPrefix(p.checked.Fragment, "*")
	if !written {
		// An alias of a pointer names no target, so Go's own name stands in.
		fragment = types.TypeString(ptr.Elem(), func(p *types.Package) string { return p.Name() })
	}
	return newType(typecheck.Type{Type: ptr.Elem(), Fragment: fragment})
}

// String returns the text that Go prints for a call without a value.
func (Void) String() string { return "()" }

// IsRuntimeCtx reports false: no value has the type.
func (Void) IsRuntimeCtx() bool { return false }

// IsStringer reports false: no value has the type.
func (Void) IsStringer() bool { return false }

func (Pointer) isType()    {}
func (Void) isType()       {}
func (NonPointer) isType() {}

type checkedType struct {
	checked typecheck.Type // its types.Type is nil in a zero value
}

func (t checkedType) String() string {
	return t.checked.Fragment
}

func (t checkedType) IsRuntimeCtx() bool {
	return isRuntimeCtx(t.checked.Type)
}

func (t checkedType) IsStringer() bool {
	return t.checked.Type != nil && types.Implements(t.checked.Type, stringer)
}

// newType returns the variant for a type of the type check.
func newType(checked typecheck.Type) Type {
	switch t := types.Unalias(checked.Type).(type) {
	case *types.Pointer:
		return Pointer{checkedType{checked}}
	case *types.Tuple:
		if t.Len() == 0 {
			return Void{}
		}
	}
	return NonPointer{checkedType{checked}}
}

// typeOrZero returns t, or a zero NonPointer for the nil of a zero value.
func typeOrZero(t Type) Type {
	if t == nil {
		return NonPointer{}
	}
	return t
}

// stringer is fmt.Stringer.
var stringer = types.NewInterfaceType([]*types.Func{
	types.NewFunc(token.NoPos, nil, "String", types.NewSignatureType(nil, nil, nil, nil,
		types.NewTuple(types.NewVar(token.NoPos, nil, "", types.Typ[types.String])), false)),
}, nil).Complete()

// runtimePath is the import path of bennu's runtime.
const runtimePath = "github.com/bilus/bennu"

// isRuntimeCtx reports whether the type is the runtime's Ctx or its alias.
//
//	lv bennu.Ctx     true
//	lv Ctx           true, with type Ctx = bennu.Ctx in the package
//	lv *bennu.Ctx    false
func isRuntimeCtx(t types.Type) bool {
	for {
		alias, ok := t.(*types.Alias)
		if !ok {
			return false
		}
		obj := alias.Obj()
		if obj.Name() == "Ctx" && obj.Pkg() != nil && obj.Pkg().Path() == runtimePath {
			return true
		}
		t = alias.Rhs()
	}
}
