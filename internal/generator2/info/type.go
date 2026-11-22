package info

import (
	"go/types"
	"strings"
)

// Type describes a Go type in a template's code.
type Type struct {
	text    string
	checked types.Type // nil in a zero Type
}

func newType(text string, checked types.Type) Type {
	return Type{text: text, checked: checked}
}

// String returns the type as Go code names it: a parameter's type as the
// templ file writes it, an expression's type as Go writes it in the
// template's package.
func (t Type) String() string {
	return t.text
}

// IsPointer reports whether the type is a pointer, under any alias.
func (t Type) IsPointer() bool {
	_, pointer := types.Unalias(t.checked).(*types.Pointer)
	return pointer
}

// IsRuntimeCtx reports whether the type is the runtime's Ctx, under any
// name or alias.
func (t Type) IsRuntimeCtx() bool {
	return isRuntimeCtx(t.checked)
}

// Elem returns the type that a pointer points to. It reports false for a
// type that is no pointer.
func (t Type) Elem() (Type, bool) {
	ptr, ok := types.Unalias(t.checked).(*types.Pointer)
	if !ok {
		return Type{}, false
	}
	text, written := strings.CutPrefix(t.text, "*")
	if !written {
		// An alias of a pointer names no target, so Go's own name stands in.
		text = types.TypeString(ptr.Elem(), func(p *types.Package) string { return p.Name() })
	}
	return newType(text, ptr.Elem()), true
}

// runtimePath is the import path of bennu's runtime.
const runtimePath = "github.com/bilus/bennu"

// isRuntimeCtx reports whether the type is the runtime's Ctx or an alias
// of it. The runtime declares Ctx as an alias itself, so the type is one
// when its chain of aliases reaches that declaration.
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
