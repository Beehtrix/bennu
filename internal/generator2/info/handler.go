package info

import (
	"go/ast"
	goparser "go/parser"
	"slices"
	"strings"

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
		return FunctionDecl[Func]{}, false
	}
	return *h.decl, true
}

// handlers holds the handler attributes of a module as the templ files
// wrote them.
type handlers struct {
	byAttribute map[*parser.ExpressionAttribute]Handler
	byTemplate  map[*parser.HTMLTemplate][]Handler // in the order of the markup
}

// collectHandlers returns the handlers of the live templates of the files.
// It reads each attribute's text as the templ file writes it.
func collectHandlers(files []TemplFile, decls *typecheck.Declarations, defs *typecheck.Definitions) handlers {
	found := handlers{
		byAttribute: map[*parser.ExpressionAttribute]Handler{},
		byTemplate:  map[*parser.HTMLTemplate][]Handler{},
	}
	for _, f := range files {
		for _, n := range f.tree.Nodes {
			node, ok := n.(*parser.HTMLTemplate)
			if !ok {
				continue
			}
			decl, ok := decls.LookupFunctionDecl(node)
			if !ok {
				continue
			}
			templ, ok := newTemplDecl(decl)
			if !ok {
				continue
			}
			t := newTemplate(templ)
			if !t.IsLive() {
				continue
			}
			for _, a := range eventAttributes(node.Children) {
				if h, ok := newHandler(a.Expression.Value, t.decl.params); ok {
					h.decl = methodDecl(defs, a)
					found.byAttribute[a] = h
					found.byTemplate[node] = append(found.byTemplate[node], h)
				}
			}
		}
	}
	return found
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

// eventAttributes returns the attributes of the nodes, and of the elements
// below them, whose name starts with phx- and whose value is an expression.
func eventAttributes(nodes []parser.Node) []*parser.ExpressionAttribute {
	var found []*parser.ExpressionAttribute
	for _, n := range nodes {
		el, ok := n.(*parser.Element)
		if !ok {
			continue
		}
		for _, a := range el.Attributes {
			if ea, ok := a.(*parser.ExpressionAttribute); ok && strings.HasPrefix(ea.Key.String(), "phx-") {
				found = append(found, ea)
			}
		}
		found = append(found, eventAttributes(el.Children)...)
	}
	return found
}

// newHandler describes a handler written as a method of one of a live
// template's parameters after the Ctx. It reports false for an expression
// of any other form, and for a template whose Ctx has no name.
//
//	c.Inc, with the parameters lv bennu.Ctx and c *Counter
func newHandler(expr string, params []Param) (Handler, bool) {
	parsed, err := goparser.ParseExpr(expr)
	if err != nil {
		return Handler{}, false
	}
	sel, ok := parsed.(*ast.SelectorExpr)
	if !ok {
		return Handler{}, false
	}
	name, ok := sel.X.(*ast.Ident)
	if !ok || len(params) == 0 || params[0].name == "" {
		return Handler{}, false
	}
	i := slices.IndexFunc(params[1:], func(p Param) bool { return p.name == name.Name })
	if i < 0 {
		return Handler{}, false
	}
	return Handler{ctx: params[0], receiver: params[1:][i], method: sel.Sel.Name}, true
}
