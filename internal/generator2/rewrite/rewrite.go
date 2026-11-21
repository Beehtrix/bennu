// Package rewrite changes templ's trees before the Go files are emitted,
// so templ's generator and the tree functions write the same code for the
// parts that bennu adds to a template.
package rewrite

import (
	"fmt"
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

// TemplateCalls rewrites each call that passes a field of the caller's
// state, in place: the call's Ctx becomes the Ctx of that field. It changes
// a call's text and replaces no node.
//
//	@cellPanel(lv, &b.Left)
//	@cellPanel(lv.WithField("Left"), &b.Left)
func TemplateCalls(p *info.Package, f info.File) error {
	for _, n := range f.Tree().Nodes {
		node, ok := n.(*parser.HTMLTemplate)
		if !ok {
			continue
		}
		for _, c := range templateCalls(node.Children) {
			call, ok := p.TemplateCall(c)
			if !ok {
				continue
			}
			field, ok := call.Field()
			if !ok {
				continue
			}
			rewritten, err := withFieldCtx(c.Expression.Value, field)
			if err != nil {
				return fmt.Errorf("%s:%d: %w", f.Path(), c.Expression.Range.From.Line+1, err)
			}
			c.Expression.Value = rewritten
		}
	}
	return nil
}

// templateCalls returns the calls among the nodes and below their
// elements.
func templateCalls(nodes []parser.Node) []*parser.TemplElementExpression {
	var found []*parser.TemplElementExpression
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.TemplElementExpression:
			found = append(found, n)
		case *parser.Element:
			found = append(found, templateCalls(n.Children)...)
		}
	}
	return found
}

// withFieldCtx returns a call's text with its first argument, the Ctx,
// replaced by the Ctx of the field.
//
//	cellPanel(lv, &b.Left)    cellPanel(lv.WithField("Left"), &b.Left)
func withFieldCtx(call, field string) (string, error) {
	parsed, err := goparser.ParseExpr(call)
	if err != nil {
		return "", fmt.Errorf("internal error: the call %s: %w", call, err)
	}
	expr, ok := parsed.(*ast.CallExpr)
	if !ok || len(expr.Args) == 0 {
		return "", fmt.Errorf("internal error: %s is no call with a Ctx argument", call)
	}
	from, to := int(expr.Args[0].Pos())-1, int(expr.Args[0].End())-1
	ctx := call[from:to]
	return call[:from] + qudyCapture(func() { emitFieldCtx(ctx, field) }) + call[to:], nil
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

// rewrittenHandlerCall returns the runtime's call for a handler's event
// name.
func rewrittenHandlerCall(h info.Handler) string {
	return qudyCapture(func() { emitHandlerCall(h) })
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
