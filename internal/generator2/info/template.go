package info

import (
	"go/types"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
)

// Template describes one template function.
type Template struct {
	sig Signature
}

func newTemplate(sig typecheck.Signature) Template {
	return Template{sig: newSignature(sig)}
}

// Signature returns the template's name, receiver and parameters.
func (t Template) Signature() Signature {
	return t.sig
}

// IsLive reports whether the template's first parameter is the runtime's
// Ctx, under any name or alias.
func (t Template) IsLive() bool {
	return len(t.sig.params) > 0 && t.sig.params[0].runtimeCtx
}

// Ctx returns a live template's Ctx parameter. It reports false for a
// plain template and for a Ctx without a name.
func (t Template) Ctx() (Param, bool) {
	if !t.IsLive() || !isName(t.sig.params[0].name) {
		return Param{}, false
	}
	return t.sig.params[0], true
}

// State returns a live template's state: the parameter after the Ctx, when
// it is a pointer with a name. It reports false for any other template,
// and for one without a Ctx to name.
func (t Template) State() (Param, bool) {
	if _, ok := t.Ctx(); !ok || len(t.sig.params) < 2 {
		return Param{}, false
	}
	state := t.sig.params[1]
	if !state.pointer || !isName(state.name) {
		return Param{}, false
	}
	return state, true
}

// isName reports whether a parameter's name is one that code can use.
func isName(name string) bool {
	return name != "" && name != "_"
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
