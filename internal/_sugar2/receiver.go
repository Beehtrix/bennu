package sugar2

import (
	"strings"

	"github.com/bilus/bennu/internal/_sugar2/path"
	"github.com/bilus/bennu/internal/_sugar2/scope"
	"github.com/bilus/bennu/internal/_sugar2/template"
	"github.com/bilus/bennu/internal/gosrc"
)

// receiverContext returns the ctx a handler's On call gets. A handler on a field of the state whose
// type the package declares gets the context of the field's path, declared on first use; any other
// handler gets the template's own ctx.
func receiverContext(h template.Handler, pkg gosrc.Package, templCtx string) string {
	own := templCtx
	sel, err := gosrc.ParseSelector(h.Method())
	if err != nil || sel.Ptr || len(sel.Path) < 2 {
		return own
	}
	root, ok := h.Scope.Lookup(sel.Path[0])
	if !ok || root.Kind != scope.State {
		return own
	}
	fieldPath := sel.Path[1:]
	pkg := templ.Package()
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
