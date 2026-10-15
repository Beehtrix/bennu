// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"strconv"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/templsrc"
)

// handlerCall is a handler attribute's livegen.On call, completed with its key and signature.
type handlerCall struct {
	attr   *parser.ExpressionAttribute // the attribute, rewritten by complete
	lv     string                       // the call's first argument
	method excerpt                      // the method value, at the handler expression's place
	key    string                       // the method's key in its table, once complete
	sig    string                       // the method's type for livegen.Method, once complete
}

func newHandlerCall(attr *parser.ExpressionAttribute, lv, method string) *handlerCall {
	return &handlerCall{attr: attr, lv: lv, method: newExcerpt(method, attr.Expression.Range.From)}
}

// complete records the key and the signature, and writes the key into the attribute.
//
//	livegen.On(lv, c.Set)   becomes   livegen.On(lv, "C:Set", c.Set)
func (c *handlerCall) complete(key, sig string) {
	c.key, c.sig = key, sig
	c.attr.Expression.Value = templsrc.LivegenPkgName + ".On(" + c.lv + ", " + strconv.Quote(key) + ", " + c.method.text + ")"
}
