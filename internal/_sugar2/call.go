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

// parseEventHandlerCall pairs the call's arguments with the method's parameters, in order,
// and rejects a count that differs. A call without arguments names the method and needs no signature.
func parseEventHandlerCall(templ liveTemplate, call gosrc.Call) (eventHandlerCall, error) {
	c := eventHandlerCall{method: call.Fun}
	if len(call.Args) == 0 {
		return c, nil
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
