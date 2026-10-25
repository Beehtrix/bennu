package sugar2

import (
	"fmt"

	"github.com/bilus/bennu/internal/_sugar2/scope"
	"github.com/bilus/bennu/internal/gosrc"
)

// arg matches an argument in a handler call to its parameter.
type arg struct {
	Param gosrc.Param
	Value string
}

// eventHandlerCall stores the handler method and its arguments, each paired with a parameter.
type eventHandlerCall struct {
	method string
	args   []arg
}

// parseEventHandlerCall accepts a bare handler method, such as c.Inc, or a call with an argument
// for each parameter, including lv. Calls without arguments are rejected.
//
//	c.Set(lv, 345)      for func (c *C) Set(lv bennu.Ctx, n int)
//	^^^^^ ^^  ^^^
//	|     |   the argument for n, sent as a value
//	|     the argument for lv
//	method
//	c.Inc               the method alone, with no arguments
//	^^^^^
//	method
func parseEventHandlerCall(expr string, sc *scope.Scope, pkg gosrc.Package) (eventHandlerCall, error) {
	// TODO: Support JS calls.
	call, err := gosrc.ParseCall(expr)
	if err != nil {
		return eventHandlerCall{method: expr}, nil
	}
	c := eventHandlerCall{method: call.Fun}
	if len(call.Args) == 0 {
		return c, fmt.Errorf("%s: write the method alone, %s, or a call with every argument", expr, call.Fun)
	}
	sig, ok := lookupMethod(call.Fun, sc, pkg)
	if !ok {
		return c, fmt.Errorf("cannot find the parameters of %s in the package", call.Fun)
	}
	if len(call.Args) != len(sig.Params) {
		return c, fmt.Errorf("%s takes %d arguments, not %d", call.Fun, len(sig.Params), len(call.Args))
	}
	for i, v := range call.Args {
		c.args = append(c.args, arg{Param: sig.Params[i], Value: v})
	}
	return c, nil
}

// lookupMethod finds a method signature in the package scan. It looks up the selector's first
// name in the scope and follows the fields from there to determine the receiver's type.
//
//	c.Stats.Add
//	^ ^^^^^ ^^^
//	| |     the method, looked up on the type the fields reach
//	| the fields, followed through the scan
//	the root, a symbol of the scope
func lookupMethod(method string, sc *scope.Scope, pkg gosrc.Package) (gosrc.Signature, bool) {
	// TODO: Support methods in other packages.
	sel, err := gosrc.ParseSelector(method)
	if err != nil || sel.Ptr {
		return gosrc.Signature{}, false
	}
	// TODO: Symbol tables for nested scopes would support the receiver being a local variable
	// that aliases a state parameter field.
	root, ok := sc.Lookup(sel.Path[0])
	if !ok {
		return gosrc.Signature{}, false
	}
	ref, ok := pkg.TypeAt(root.Type, sel.Path[1:]...)
	if !ok {
		return gosrc.Signature{}, false
	}
	typ, found := pkg.Type(ref)
	if !found {
		return gosrc.Signature{}, false
	}
	return typ.Method(sel.Sel)
}
