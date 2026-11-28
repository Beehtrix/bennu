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
	path   *Path // nil for a call that names no part of the caller's state
}

// Callee returns the called template.
func (c TemplateCall) Callee() Template {
	return c.callee
}

// Path returns the way from the caller's state to the part that the call
// passes as the callee's state. It reports false for a call of any other
// form.
//
//	@cellPanel(lv, &b.Left)    the field Left, in a template with lv bennu.Ctx and b *Board
func (c TemplateCall) Path() (Path, bool) {
	if c.path == nil {
		var zero Path
		return zero, false
	}
	return *c.path, true
}

// collectTemplateCalls returns the calls to templates, example:
//
//	@cellPanel(lv, &b.Left)
func collectTemplateCalls(files []TemplFile, decls *typecheck.Declarations) map[*parser.TemplElementExpression]TemplateCall {
	type caller struct {
		node     *parser.HTMLTemplate
		template Template // zero for a template without a declaration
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
			decl, ok := decls.LookupFunctionDecl(node)
			if !ok {
				callers[dir] = append(callers[dir], caller{node: node, template: zeroTemplate})
				continue
			}
			templ, ok := newTemplDecl(decl)
			if !ok {
				callers[dir] = append(callers[dir], caller{node: node, template: zeroTemplate})
				continue
			}
			template := newTemplate(templ)
			callers[dir] = append(callers[dir], caller{node: node, template: template})
			if decl.Receiver != nil {
				continue
			}
			if callees[dir] == nil {
				callees[dir] = map[string]Template{}
			}
			callees[dir][decl.Name] = template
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
					found[c] = TemplateCall{callee: callee, path: statePath(call, from.template, callee)}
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

// statePath returns the way from the caller's state to the part that a
// call passes as the callee's state, or nil for a call of any other form:
// the caller's Ctx by its name, then the address of a field of the
// caller's state.
//
//	cellPanel(lv, &b.Left)    the field Left, in a template with lv bennu.Ctx and b *Board
func statePath(call *ast.CallExpr, caller, callee Template) *Path {
	ctx, hasCtx := caller.Ctx()
	state, hasState := caller.State()
	if _, ok := callee.State(); !ok || !hasCtx || !hasState || len(call.Args) < 2 {
		return nil
	}
	if arg, ok := call.Args[0].(*ast.Ident); !ok || arg.Name != ctx.name {
		return nil
	}
	addr, ok := call.Args[1].(*ast.UnaryExpr)
	if !ok || addr.Op != token.AND {
		return nil
	}
	sel, ok := addr.X.(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	if of, ok := sel.X.(*ast.Ident); !ok || of.Name != state.name {
		return nil
	}
	path := NewPath(NewFieldStep(sel.Sel.Name))
	return &path
}
