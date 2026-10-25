package handler

import (
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/_sugar2/gocode"
	"github.com/bilus/bennu/internal/_sugar2/path"
	"github.com/bilus/bennu/internal/_sugar2/scope"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

// LATER: TODO: Given two event handlers on one <element> with the same
// parameter name, addValues rejects the second handler's value even if it's
// identical.

// Desugar rewrites the handler by adding a phx-value attribute for each call argument,
// then replacing the expression with a livegen.On call using the receiver's context.
func (h Handler) Desugar(info gocode.TypeInfo) error {
	if err := h.addValues(newValueAttributes(skipCtx(h.Call.Args))); err != nil {
		return err
	}
	h.update(generateEventHandler(h.receiverContext(info), h.Key, h.Call.Method))
	return nil
}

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
func (h Handler) receiverContext(info gocode.TypeInfo) string {
	lv, _ := h.Scope.Find(scope.Context(nil))
	own := lv.Name
	sel, err := gosrc.ParseSelector(h.Call.Method)
	if err != nil || sel.Ptr || len(sel.Path) < 2 {
		return own
	}
	root, ok := h.Scope.Lookup(sel.Path[0])
	if !ok || root.Kind != scope.State {
		return own
	}
	fieldPath := sel.Path[1:]
	typ, ok := info.At(root.Type, fieldPath...)
	if !ok {
		return own
	}
	p := path.Fields(fieldPath...)
	if ctx, ok := h.Scope.Find(scope.Context(p)); ok {
		return ctx.Name
	}
	target := strings.Join(sel.Path, ".")
	if !typ.Pointer() {
		target = "&" + target
	}
	newCtx := h.Scope.Root().Declare(scope.Symbol{Kind: scope.Ctx, Type: lv.Type, Path: p, Target: target})
	return newCtx.Name
}

// skipCtx selects the arguments that send values, leaving out the method's bennu.Ctx.
func skipCtx(args []gocode.Arg) []gocode.Arg {
	var values []gocode.Arg
	for _, a := range args {
		if !templsrc.IsCtx(a.Param) {
			values = append(values, a)
		}
	}
	return values
}

// newValueAttributes creates a phx-value attribute for each argument, named after its parameter.
func newValueAttributes(args []gocode.Arg) []*parser.ExpressionAttribute {
	var attrs []*parser.ExpressionAttribute
	for _, a := range args {
		attrs = append(attrs, newValueAttribute(a.Param.Name, a.Value))
	}
	return attrs
}

// newValueAttribute creates a phx-value attribute that sends an argument using its parameter's name.
func newValueAttribute(name, value string) *parser.ExpressionAttribute {
	return &parser.ExpressionAttribute{
		Key:        parser.ConstantAttributeKey{Name: generateValueAttrName(name)},
		Expression: parser.Expression{Value: value},
	}
}
