// Package rewrite changes templ's trees before the Go files are emitted,
// so templ's generator and the tree functions write the same code for the
// parts that bennu adds to a template.
package rewrite

import (
	"go/ast"
	goparser "go/parser"
	"slices"
	"strconv"
	"strings"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info"
)

// livegenPath is the import path of the runtime's package for generated
// code.
const livegenPath = "github.com/bilus/bennu/livegen"

// Handlers rewrites each handler attribute of the file's live templates
// into the runtime's call for the event's name, in place. It changes an
// attribute's text and adds the runtime's import; it replaces no node.
//
//	<button phx-click={ c.Inc }>+</button>
//	<button phx-click={ livegen.On(lv, "Inc", c.Inc) }>+</button>
func Handlers(p *info.Package, f info.File) {
	tree := f.Tree()
	rewritten := false
	for _, n := range tree.Nodes {
		node, ok := n.(*parser.HTMLTemplate)
		if !ok {
			continue
		}
		t, ok := p.Template(node)
		if !ok || !t.IsLive() {
			continue
		}
		var names []string
		for _, param := range t.Signature().Params() {
			names = append(names, param.Name())
		}
		for _, a := range handlerAttributes(node.Children) {
			if call, ok := handlerCall(a.Expression.Value, names); ok {
				a.Expression.Value = call
				rewritten = true
			}
		}
	}
	if rewritten && !importsLivegen(tree) {
		imp := &parser.TemplateFileGoExpression{Expression: parser.Expression{Value: "import " + strconv.Quote(livegenPath)}}
		tree.Nodes = slices.Insert(tree.Nodes, 0, parser.TemplateFileNode(imp))
	}
}

// handlerAttributes returns the attributes of the nodes, and of the
// elements below them, whose name starts with phx- and whose value is an
// expression.
func handlerAttributes(nodes []parser.Node) []*parser.ExpressionAttribute {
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
		found = append(found, handlerAttributes(el.Children)...)
	}
	return found
}

// handlerCall returns the runtime's call for a handler written as a method
// of one of the template's parameters. The first parameter is the Ctx. It
// reports false for an expression of any other form.
//
//	c.Inc, with the parameters lv and c    livegen.On(lv, "Inc", c.Inc)
func handlerCall(expr string, params []string) (string, bool) {
	parsed, err := goparser.ParseExpr(expr)
	if err != nil {
		return "", false
	}
	sel, ok := parsed.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	receiver, ok := sel.X.(*ast.Ident)
	if !ok || len(params) == 0 || params[0] == "" || !slices.Contains(params[1:], receiver.Name) {
		return "", false
	}
	method := sel.Sel.Name
	return "livegen.On(" + params[0] + ", " + strconv.Quote(method) + ", " + receiver.Name + "." + method + ")", true
}

// importsLivegen reports whether the templ file's Go code imports the
// runtime's package for generated code.
func importsLivegen(tree *parser.TemplateFile) bool {
	for _, n := range tree.Nodes {
		if g, ok := n.(*parser.TemplateFileGoExpression); ok && strings.Contains(g.Expression.Value, strconv.Quote(livegenPath)) {
			return true
		}
	}
	return false
}
