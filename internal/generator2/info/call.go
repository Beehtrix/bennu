package info

import (
	"go/ast"
	goparser "go/parser"
	"go/token"
	"path/filepath"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
)

// TemplateCall describes a call to a template, example:
//
//	@cellPanel(lv, &b.Left)
type TemplateCall struct {
	callee Template
	field  string // empty for a call that names no field of the caller's state
}

// Callee returns the called template.
func (c TemplateCall) Callee() Template {
	return c.callee
}

// Field returns the field of the caller's state that the call passes as
// the callee's state. It reports false for a call of any other form.
//
//	@cellPanel(lv, &b.Left)    Left, in a template with lv bennu.Ctx and b *Board
func (c TemplateCall) Field() (string, bool) {
	return c.field, c.field != ""
}

// collectTemplateCalls returns the calls to templates, example:
//
//	@cellPanel(lv, &b.Left)
func collectTemplateCalls(files []File, index *typecheck.Index) map[*parser.TemplElementExpression]TemplateCall {
	type caller struct {
		node     *parser.HTMLTemplate
		template Template // zero for a template without a signature
	}
	callers := map[string][]caller{}            // by directory
	callees := map[string]map[string]Template{} // by directory, then by name
	for _, f := range files {
		dir := filepath.Dir(f.path)
		for _, n := range f.tree.Nodes {
			node, ok := n.(*parser.HTMLTemplate)
			if !ok {
				continue
			}
			sig, ok := index.Signature(node)
			if !ok {
				callers[dir] = append(callers[dir], caller{node: node})
				continue
			}
			callers[dir] = append(callers[dir], caller{node: node, template: newTemplate(sig)})
			if sig.Receiver != nil {
				continue
			}
			if callees[dir] == nil {
				callees[dir] = map[string]Template{}
			}
			callees[dir][sig.Name] = newTemplate(sig)
		}
	}
	found := map[*parser.TemplElementExpression]TemplateCall{}
	for dir, inDir := range callers {
		for _, from := range inDir {
			for _, c := range templateCallNodes(from.node.Children) {
				name, call, ok := parseTemplateCall(c.Expression.Value)
				if !ok {
					continue
				}
				if callee, ok := callees[dir][name]; ok {
					found[c] = TemplateCall{callee: callee, field: stateField(call, from.template, callee)}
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

// parseTemplateCall returns the function's name and the call of an
// expression that calls a function by a plain name. It reports false for
// an expression of any other form.
//
//	cellPanel(lv, &b.Left)    cellPanel
func parseTemplateCall(expr string) (string, *ast.CallExpr, bool) {
	parsed, err := goparser.ParseExpr(expr)
	if err != nil {
		return "", nil, false
	}
	call, ok := parsed.(*ast.CallExpr)
	if !ok {
		return "", nil, false
	}
	name, ok := call.Fun.(*ast.Ident)
	if !ok {
		return "", nil, false
	}
	return name.Name, call, true
}

// stateField returns the field of the caller's state that a call passes
// as the callee's state, or nothing for a call of any other form: the
// caller's Ctx by its name, then the address of a field of the caller's
// state.
//
//	cellPanel(lv, &b.Left)    Left, in a template with lv bennu.Ctx and b *Board
func stateField(call *ast.CallExpr, caller, callee Template) string {
	ctx, hasCtx := caller.Ctx()
	state, hasState := caller.State()
	if _, ok := callee.State(); !ok || !hasCtx || !hasState || len(call.Args) < 2 {
		return ""
	}
	if arg, ok := call.Args[0].(*ast.Ident); !ok || arg.Name != ctx.name {
		return ""
	}
	addr, ok := call.Args[1].(*ast.UnaryExpr)
	if !ok || addr.Op != token.AND {
		return ""
	}
	sel, ok := addr.X.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	if of, ok := sel.X.(*ast.Ident); !ok || of.Name != state.name {
		return ""
	}
	return sel.Sel.Name
}
