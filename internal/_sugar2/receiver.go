package sugar2

import (
	"strings"

	"github.com/bilus/bennu/internal/gosrc"
)

// receiverContext returns the ctx a handler's On call gets. A handler on a field of the state whose
// type the package declares gets the context of the field's path, declared on first use; any other
// handler gets the template's own ctx.
func receiverContext(h eventHandler, method string, templ liveTemplate) string {
	own := templ.LvParam()
	sel, err := gosrc.ParseSelector(method)
	if err != nil || sel.Ptr || len(sel.Path) < 2 {
		return own
	}
	root, ok := h.scope.lookup(sel.Path[0])
	if !ok || root.kind != stateSymbol {
		return own
	}
	fieldPath := sel.Path[1:]
	ref, ok := templ.pkg.TypeAt(root.typ, fieldPath...)
	if !ok {
		return own
	}
	if _, declared := templ.pkg.Type(ref); !declared {
		return own
	}
	path := fieldSteps(strings.Join(fieldPath, "."))
	if ctx, ok := h.scope.context(path); ok {
		return ctx.name
	}
	target := strings.Join(sel.Path, ".")
	if !ref.Pointer {
		target = "&" + target
	}
	ctx, _ := h.scope.context(nil)
	newCtx := h.scope.root().declare(symbol{kind: ctxSymbol, typ: ctx.typ, path: path, target: target})
	return newCtx.name
}
