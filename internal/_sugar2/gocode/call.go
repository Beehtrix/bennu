package gocode

import (
	"fmt"
	"strings"

	"github.com/bilus/bennu/internal/_sugar2/scope"
	"github.com/bilus/bennu/internal/gosrc"
)

// Call stores the handler method and its arguments, each matched to a parameter.
type Call struct {
	Method string
	Args   []Arg
}

// Arg holds an argument from a handler call and the matching parameter.
type Arg struct {
	Param gosrc.Param
	Value string
}

// ParseCall accepts a bare handler method, such as c.Inc, or a call with an argument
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
func (ti TypeInfo) ParseCall(expr string, sc *scope.Scope) (Call, error) {
	// TODO: Support JS calls.
	call, err := gosrc.ParseCall(expr)
	if err != nil {
		return Call{Method: expr}, nil
	}
	c := Call{Method: call.Fun}
	if len(call.Args) == 0 {
		return c, fmt.Errorf("%s: write the method alone, %s, or a call with every argument", expr, call.Fun)
	}
	sig, err := ti.lookupMethod(call.Fun, sc)
	if err != nil {
		return c, err
	}
	if len(call.Args) != len(sig.Params) {
		return c, fmt.Errorf("%s takes %d arguments, not %d", call.Fun, len(sig.Params), len(call.Args))
	}
	for i, v := range call.Args {
		c.Args = append(c.Args, Arg{Param: sig.Params[i], Value: v})
	}
	return c, nil
}

// lookupMethod looks up a method's signature in the package scan. It finds the selector's first
// name in the scope, then follows the fields to determine the receiver's type. If a step fails,
// the error says which one: the root, the fields or the method.
//
//	c.Stats.Add
//	^ ^^^^^ ^^^
//	| |     the method, looked up on the type the fields reach
//	| the fields, followed through the scan
//	the root, a symbol of the scope
func (ti TypeInfo) lookupMethod(method string, sc *scope.Scope) (gosrc.Signature, error) {
	// TODO: Support methods in other packages.
	sel, err := gosrc.ParseSelector(method)
	if err != nil || sel.Ptr {
		return gosrc.Signature{}, fmt.Errorf("cannot find the parameters of %s in the package", method)
	}
	// TODO: Symbol tables for nested scopes would support the receiver being a local variable
	// that aliases a state parameter field.
	root, ok := sc.Lookup(sel.Path[0])
	if !ok {
		return gosrc.Signature{}, fmt.Errorf("%s: %s is not a parameter of the template", method, sel.Path[0])
	}
	typ, ok := ti.At(root.Type, sel.Path[1:]...)
	if !ok {
		return gosrc.Signature{}, fmt.Errorf("%s: the type of %s is not declared in the package", method, strings.Join(sel.Path, "."))
	}
	sig, ok := typ.Method(sel.Sel)
	if !ok {
		return gosrc.Signature{}, fmt.Errorf("cannot find the parameters of %s in the package", method)
	}
	return sig, nil
}
