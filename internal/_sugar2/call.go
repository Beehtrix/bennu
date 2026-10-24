package sugar2

import (
	"fmt"

	"github.com/bilus/bennu/internal/gosrc"
)

// arg pairs a handler call's argument with its corresponding parameter.
type arg struct {
	Param gosrc.Param
	Value string
}

// eventHandlerCall holds a handler's method and arguments, with a parameter for each argument.
type eventHandlerCall struct {
	method string
	args   []arg
}

// parseEventHandlerCall reads a handler expression as a bare method, such as c.Inc, or a call
// with an argument for every parameter, including lv. It rejects calls with no arguments.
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

// Method returns the handler's method exactly as written, such as c.Inc.
func (c eventHandlerCall) Method() string {
	return c.method
}

// Args returns the call's arguments paired with their parameters.
func (c eventHandlerCall) Args() []arg {
	return c.args
}
