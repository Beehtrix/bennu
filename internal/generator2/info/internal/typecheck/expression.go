package typecheck

import (
	"go/ast"
	"go/types"

	parser "github.com/a-h/templ/parser/v2"
	"golang.org/x/tools/go/packages"
)

// Expression is a template's expression.
type Expression struct {
	Type types.Type
	Text string
	// Imports are the imports that the expression uses, sorted by path,
	// then name.
	Imports []Import
}

// LookupExpression returns information about the expression.
func (x *Index) LookupExpression(e *parser.Expression) (Expression, bool) {
	checked, ok := x.expressions[e]
	return checked, ok
}

// textExpressions returns the expressions in a template, in the order they appear.
//
//	<p>{ c.Count }</p>    c.Count
//
// TODO(bilus): Type-check all types of expressions, with a function body that
// repeats the template's branches, loops and code blocks.
func textExpressions(t *parser.HTMLTemplate) []*parser.Expression {
	exprs, flat := textExpressionsOf(t.Children)
	if !flat {
		return nil
	}
	return exprs
}

// textExpressionsOf returns the expression the nodes contain, in the order they
// appear,
func textExpressionsOf(nodes []parser.Node) ([]*parser.Expression, bool) {
	var exprs []*parser.Expression
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.Text, *parser.Whitespace, *parser.DocType, *parser.HTMLComment, *parser.TemplElementExpression:
		case *parser.StringExpression:
			exprs = append(exprs, &n.Expression)
		case *parser.Element:
			below, flat := textExpressionsOf(n.Children)
			if !flat {
				return nil, false
			}
			exprs = append(exprs, below...)
		default:
			return nil, false
		}
	}
	return exprs, true
}

// addExpressions records an expression in the template.
func (x *Index) addExpressions(pkg *packages.Package, fn *ast.FuncDecl, t *parser.HTMLTemplate) {
	exprs := textExpressions(t)
	if fn.Body == nil || len(fn.Body.List) != len(exprs) {
		return
	}
	for i, stmt := range fn.Body.List {
		assign, ok := stmt.(*ast.AssignStmt)
		if !ok || len(assign.Rhs) != 1 {
			continue
		}
		checked, ok := pkg.TypesInfo.Types[assign.Rhs[0]]
		if !ok || checked.Type == nil {
			continue
		}
		x.expressions[exprs[i]] = Expression{
			Type:    checked.Type,
			Text:    types.TypeString(checked.Type, types.RelativeTo(pkg.Types)),
			Imports: importsOf(pkg, assign.Rhs[0]),
		}
	}
}
