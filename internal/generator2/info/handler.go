package info

import (
	"go/ast"
	goparser "go/parser"
	"slices"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
)

// Handler describes a handler attribute: a method of one of the template's
// parameters, bound to an event.
//
//	<button phx-click={ c.Inc }>+</button>
type Handler struct {
	ctx      Param
	receiver Param
	method   string
	decl     *FunctionDecl[Func] // nil when the expression names no declared method
}

// Ctx returns the template's Ctx parameter.
func (h Handler) Ctx() Param {
	return h.ctx
}

// Receiver returns the template's parameter whose method handles the event.
func (h Handler) Receiver() Param {
	return h.receiver
}

// Method returns the name of the handling method.
func (h Handler) Method() string {
	return h.method
}

// Decl returns the handling method's declaration. It reports false for a
// handler that names no declared method, such as a field of a function type.
func (h Handler) Decl() (FunctionDecl[Func], bool) {
	if h.decl == nil {
		var zero FunctionDecl[Func]
		return zero, false
	}
	return *h.decl, true
}

// methodDecl returns the declaration of the method that a handler
// attribute names, or nil when the type check knows none.
func methodDecl(defs *typecheck.Definitions, a *parser.ExpressionAttribute) *FunctionDecl[Func] {
	checked, ok := defs.LookupExpression(&a.Expression)
	if !ok || checked.Func == nil {
		return nil
	}
	decl, ok := newFuncDecl(*checked.Func)
	if !ok {
		return nil
	}
	return &decl
}

// newHandler describes a handler written as a method of one of a live
// template's parameters after the Ctx. It reports false for an expression
// of any other form, and for a template whose Ctx has no name.
//
//	c.Inc, with the parameters lv bennu.Ctx and c *Counter
func newHandler(expr string, params []Param) (Handler, bool) {
	parsed, err := goparser.ParseExpr(expr)
	if err != nil {
		return zeroHandler, false
	}
	sel, ok := parsed.(*ast.SelectorExpr)
	if !ok {
		return zeroHandler, false
	}
	name, ok := sel.X.(*ast.Ident)
	if !ok || len(params) == 0 || params[0].name == "" {
		return zeroHandler, false
	}
	i := slices.IndexFunc(params[1:], func(p Param) bool { return p.name == name.Name })
	if i < 0 {
		return zeroHandler, false
	}
	return Handler{ctx: params[0], receiver: params[1:][i], method: sel.Sel.Name, decl: nil}, true
}

// zeroHandler is the result beside false: no attribute names a handler.
var zeroHandler Handler
