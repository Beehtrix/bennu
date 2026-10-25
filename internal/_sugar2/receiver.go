package sugar2

import (
	"strings"

	"github.com/bilus/bennu/internal/_sugar2/path"
	"github.com/bilus/bennu/internal/_sugar2/scope"
	"github.com/bilus/bennu/internal/_sugar2/template"
	"github.com/bilus/bennu/internal/gosrc"
)

// receiverContext chooses the ctx for a handler's On call. If the handler belongs to a state field
// with a type declared in the package, it uses the field path's context, declaring it on first use.
// All other handlers use the template's own ctx.
//
//	b.Stats.Hit         _lv_1, the context of the path Stats, declared on first use
//	^ ^^^^^ ^^^
//	| |     the method, no part of the path
//	| the receiver's fields: the path, when the package declares the field's type
//	the state
//	c.Inc               lv: the state is its own receiver
//	b.Timer.Reset       lv: time.Timer is not in the package
func receiverContext(h template.Handler, method string, pkg gosrc.Package, templCtx string) string {
	own := templCtx
	sel, err := gosrc.ParseSelector(method)
	if err != nil || sel.Ptr || len(sel.Path) < 2 {
		return own
	}
	root, ok := h.Scope.Lookup(sel.Path[0])
	if !ok || root.Kind != scope.State {
		return own
	}
	fieldPath := sel.Path[1:]
	ref, ok := pkg.TypeAt(root.Type, fieldPath...)
	if !ok {
		return own
	}
	if _, declared := pkg.Type(ref); !declared {
		return own
	}
	p := path.Fields(fieldPath...)
	if ctx, ok := h.Scope.Find(scope.Context(p)); ok {
		return ctx.Name
	}
	target := strings.Join(sel.Path, ".")
	if !ref.Pointer {
		target = "&" + target
	}
	ctx, _ := h.Scope.Find(scope.Context(nil))
	newCtx := h.Scope.Root().Declare(scope.Symbol{Kind: scope.Ctx, Type: ctx.Type, Path: p, Target: target})
	return newCtx.Name
}
