package sugar2

import (
	"fmt"

	"github.com/bilus/bennu/internal/gosrc"
)

// arg is an argument of a handler's call, with the parameter it fills.
type arg struct {
	Param gosrc.Param
	Value string
}

// eventHandlerCall is a handler's call: its method and its arguments, each with its parameter.
type eventHandlerCall struct {
	method string
	args   []arg
}

// parseEventHandlerCall reads a handler's expression: the method alone, c.Inc, or a call whose
// arguments mirror the method's parameters, lv included. A call without arguments is rejected.
func parseEventHandlerCall(templ liveTemplate, expr string) (eventHandlerCall, error) {
	call, err := gosrc.ParseCall(expr)
	if err != nil {
		return eventHandlerCall{method: expr}, nil
	}
	c := eventHandlerCall{method: call.Fun}
	if len(call.Args) == 0 {
		return c, fmt.Errorf("%s: write the method alone, %s, or a call with every argument", expr, call.Fun)
	}
	sig, ok := templ.LookupHandlerMethod(call.Fun)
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

// Method returns the method the handler names, as written: c.Inc.
func (c eventHandlerCall) Method() string {
	return c.method
}

// Args returns the call's arguments, each with its parameter.
func (c eventHandlerCall) Args() []arg {
	return c.args
}
