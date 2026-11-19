package info

import (
	"go/types"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
)

// Template describes one template function.
type Template struct {
	name    string
	params  string
	live    bool
	imports []Import
}

// newTemplate collects info about a template from its text, its checked
// signature and the imports that the signature names.
//
//	page(lv bennu.Ctx, c *Counter)
//	^^^^ ^^^^^^^^^^^^^^^^^^^^^^^^
//	name params
func newTemplate(t *parser.HTMLTemplate, sig *types.Signature, named []typecheck.Import) Template {
	name, rest, _ := strings.Cut(t.Expression.Value, "(")
	if end := strings.LastIndexByte(rest, ')'); end >= 0 {
		rest = rest[:end]
	}
	live := sig.Params().Len() > 0 && isRuntimeCtx(sig.Params().At(0).Type())
	imports := make([]Import, len(named))
	for i, n := range named {
		imports[i] = NewImport(n.Name, n.Path)
	}
	return Template{name: strings.TrimSpace(name), params: rest, live: live, imports: imports}
}

// Name returns the template's name.
func (t Template) Name() string {
	return t.name
}

// Params returns the parameter list's text, without its parentheses.
func (t Template) Params() string {
	return t.params
}

// IsLive reports whether the template's first parameter is the runtime's
// Ctx, under any name or alias.
func (t Template) IsLive() bool {
	return t.live
}

// Imports returns the imports that the template's signature names, sorted
// by path.
func (t Template) Imports() []Import {
	return slices.Clone(t.imports)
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
