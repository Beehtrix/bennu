// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

// handlerCall is a handler attribute's livegen.On call, completed with its signature.
type handlerCall struct {
	lv     string  // the call's first argument
	key    string  // the method's key in its table
	method excerpt // the method value, at the handler expression's place
	sig    string  // the method's type for livegen.Method, once complete
}

func newHandlerCall(lv, key string, method excerpt) *handlerCall {
	return &handlerCall{lv: lv, key: key, method: method}
}

// complete records the method's signature.
func (c *handlerCall) complete(sig string) { c.sig = sig }
