// Package rewrite changes templ's trees before the Go files are emitted,
// so templ's generator and the tree functions write the same code for the
// parts that bennu adds to a template.
package rewrite

import (
	"slices"
	"strconv"
	"strings"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info"
)

// livegenPath is the import path of the runtime's package for generated
// code.
const livegenPath = "github.com/bilus/bennu/livegen"

// Handlers rewrites each handler attribute of the file into the runtime's
// call for the event's name, in place. It changes an attribute's text and
// adds the runtime's import; it replaces no node.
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
		for _, a := range expressionAttributes(node.Children) {
			if h, ok := p.Handler(a); ok {
				a.Expression.Value = rewrittenHandlerCall(h)
				rewritten = true
			}
		}
	}
	if rewritten {
		addImport(tree, livegenPath)
	}
}

// expressionAttributes returns the attributes of the nodes, and of the
// elements below them, whose value is an expression.
func expressionAttributes(nodes []parser.Node) []*parser.ExpressionAttribute {
	var found []*parser.ExpressionAttribute
	for _, n := range nodes {
		el, ok := n.(*parser.Element)
		if !ok {
			continue
		}
		for _, a := range el.Attributes {
			if ea, ok := a.(*parser.ExpressionAttribute); ok {
				found = append(found, ea)
			}
		}
		found = append(found, expressionAttributes(el.Children)...)
	}
	return found
}

// rewrittenHandlerCall returns the runtime's call for a handler's event name.
//
//	livegen.On(lv, "Inc", c.Inc)
func rewrittenHandlerCall(h info.Handler) string {
	method := h.Receiver().Name() + "." + h.Method()
	return "livegen.On(" + h.Ctx().Name() + ", " + strconv.Quote(h.Method()) + ", " + method + ")"
}

func addImport(tree *parser.TemplateFile, path string) {
	if hasImport(tree, path) {
		return
	}
	imp := &parser.TemplateFileGoExpression{Expression: parser.Expression{Value: "import " + strconv.Quote(path)}}
	tree.Nodes = slices.Insert(tree.Nodes, 0, parser.TemplateFileNode(imp))
}

func hasImport(tree *parser.TemplateFile, path string) bool {
	for _, n := range tree.Nodes {
		if g, ok := n.(*parser.TemplateFileGoExpression); ok && strings.Contains(g.Expression.Value, strconv.Quote(path)) {
			return true
		}
	}
	return false
}
