package info

import (
	"go/ast"
	goparser "go/parser"
	"path/filepath"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
)

// TemplateCall describes a call to a template, example:
//
//	@cellPanel(lv, &b.Left)
type TemplateCall struct {
	callee Template
}

// Callee returns the called template.
func (c TemplateCall) Callee() Template {
	return c.callee
}

// collectTemplateCalls returns the calls to templates, example:
//
//	@cellPanel(lv, &b.Left)
func collectTemplateCalls(files []File, index *typecheck.Index) map[*parser.TemplElementExpression]TemplateCall {
	nodes := map[string][]*parser.HTMLTemplate{} // by directory
	callees := map[string]map[string]Template{}  // by directory, then by name
	for _, f := range files {
		dir := filepath.Dir(f.path)
		for _, n := range f.tree.Nodes {
			node, ok := n.(*parser.HTMLTemplate)
			if !ok {
				continue
			}
			nodes[dir] = append(nodes[dir], node)
			sig, ok := index.Signature(node)
			if !ok || sig.Receiver != nil {
				continue
			}
			if callees[dir] == nil {
				callees[dir] = map[string]Template{}
			}
			callees[dir][sig.Name] = newTemplate(sig)
		}
	}
	found := map[*parser.TemplElementExpression]TemplateCall{}
	for dir, inDir := range nodes {
		for _, node := range inDir {
			for _, c := range templateCallNodes(node.Children) {
				name, ok := calledTemplateName(c.Expression.Value)
				if !ok {
					continue
				}
				if callee, ok := callees[dir][name]; ok {
					found[c] = TemplateCall{callee: callee}
				}
			}
		}
	}
	return found
}

func templateCallNodes(nodes []parser.Node) []*parser.TemplElementExpression {
	var found []*parser.TemplElementExpression
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.TemplElementExpression:
			found = append(found, n)
		case *parser.Element:
			found = append(found, templateCallNodes(n.Children)...)
		}
	}
	return found
}

// calledTemplateName returns the function's name of a call by a plain name. It
// reports false for an expression of any other form.
//
//	cellPanel(lv, &b.Left)    cellPanel
func calledTemplateName(expr string) (string, bool) {
	parsed, err := goparser.ParseExpr(expr)
	if err != nil {
		return "", false
	}
	call, ok := parsed.(*ast.CallExpr)
	if !ok {
		return "", false
	}
	name, ok := call.Fun.(*ast.Ident)
	if !ok {
		return "", false
	}
	return name.Name, true
}
