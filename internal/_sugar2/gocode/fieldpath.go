package gocode

import (
	goast "go/ast"
	goparser "go/parser"
	"go/token"

	"github.com/bilus/bennu/internal/_sugar2/path"
	"github.com/bilus/bennu/internal/_sugar2/scope"
)

// FieldPath reads the fields an expression selects from a symbol of the scope.
// &b.Left.Inner gives b and Left.Inner, b.Items[1:] gives b and Items, b gives
// b with no fields. A call, an index, a literal or an unknown name gives false.
func FieldPath(expr string, sc *scope.Scope) (scope.Symbol, path.Path, bool) {
	e, err := goparser.ParseExpr(expr)
	if err != nil {
		return scope.Symbol{}, nil, false
	}
	root, fields, ok := fieldChain(e)
	if !ok {
		return scope.Symbol{}, nil, false
	}
	sym, ok := sc.Lookup(root)
	if !ok {
		return scope.Symbol{}, nil, false
	}
	return sym, path.Fields(fields...), true
}

// fieldChain reads an expression's root name and the fields selected from it,
// through parentheses, &, * and slicing. Any other form gives false.
func fieldChain(e goast.Expr) (string, []string, bool) {
	switch e := e.(type) {
	case *goast.ParenExpr:
		return fieldChain(e.X)
	case *goast.StarExpr:
		return fieldChain(e.X)
	case *goast.SliceExpr:
		return fieldChain(e.X)
	case *goast.UnaryExpr:
		if e.Op == token.AND {
			return fieldChain(e.X)
		}
	case *goast.SelectorExpr:
		root, fields, ok := fieldChain(e.X)
		return root, append(fields, e.Sel.Name), ok
	case *goast.Ident:
		return e.Name, nil, true
	}
	return "", nil, false
}
