package info

import (
	"go/ast"
	goparser "go/parser"
	"go/token"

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

// collectTemplateCalls returns the calls to templates of the caller's own
// package, with the callee that the type check resolves, example:
//
//	@cellPanel(lv, &b.Left)
func collectTemplateCalls(files []TemplFile, decls *typecheck.Declarations, defs *typecheck.Definitions) map[*parser.TemplElementExpression]TemplateCall {
	found := map[*parser.TemplElementExpression]TemplateCall{}
	for _, f := range files {
		for _, n := range f.file.Tree.Nodes {
			node, ok := n.(*parser.HTMLTemplate)
			if !ok {
				continue
			}
			decl, ok := decls.LookupFunctionDecl(node)
			if !ok {
				continue
			}
			caller := zeroTemplate
			if templ, ok := newTemplDecl(decl); ok {
				caller = newTemplate(templ)
			}
			for _, c := range templateCallNodes(node.Children) {
				callee, ok := calledTemplate(defs, c, decl.PkgPath)
				if !ok {
					continue
				}
				call, ok := parseTemplateCall(c.Expression.Value)
				if !ok {
					continue
				}
				found[c] = TemplateCall{callee: callee, path: statePath(call, caller, callee)}
			}
		}
	}
	return found
}

// calledTemplate returns the template that a call names, as the type check
// resolves it. It reports false for a function that is no template of the
// package pkgPath, and for a template with a receiver.
//
//	@cellPanel(lv, &b.Left)    the template cellPanel, not a parameter of that name
func calledTemplate(defs *typecheck.Definitions, c *parser.TemplElementExpression, pkgPath string) (Template, bool) {
	checked, ok := defs.LookupExpression(&c.Expression)
	if !ok || checked.Func == nil || checked.Func.PkgPath != pkgPath || checked.Func.Receiver != nil {
		return zeroTemplate, false
	}
	templ, ok := newTemplDecl(*checked.Func)
	if !ok {
		return zeroTemplate, false
	}
	return newTemplate(templ), true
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

// parseTemplateCall returns the call of an expression that calls a
// function. It reports false for an expression of any other form.
//
//	cellPanel(lv, &b.Left)
func parseTemplateCall(expr string) (*ast.CallExpr, bool) {
	parsed, err := goparser.ParseExpr(expr)
	if err != nil {
		return nil, false
	}
	call, ok := parsed.(*ast.CallExpr)
	return call, ok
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
