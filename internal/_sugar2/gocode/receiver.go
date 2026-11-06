package gocode

import (
	goast "go/ast"
	goparser "go/parser"
	"go/token"
)

// Receiver returns the name at the start of a chain of selectors and calls: lv
// for lv.WithID(x). It returns false if the chain starts with anything else, such as a literal or index.
func Receiver(expr string) (string, bool) {
	id, _, ok := receiver(expr)
	if !ok {
		return "", false
	}
	return id.Name, true
}

// ReplaceReceiver replaces expr's receiver with text. Replacing lv in lv.WithID(x)
// with lv.WithField("Left") gives lv.WithField("Left").WithID(x).
// If expr has no receiver, it returns expr unchanged.
func ReplaceReceiver(expr, text string) string {
	id, fset, ok := receiver(expr)
	if !ok {
		return expr
	}
	from := fset.Position(id.Pos()).Offset
	to := fset.Position(id.End()).Offset
	return expr[:from] + text + expr[to:]
}

// receiver finds the identifier a chain of selectors, calls and parentheses starts from.
func receiver(expr string) (*goast.Ident, *token.FileSet, bool) {
	fset := token.NewFileSet()
	e, err := goparser.ParseExprFrom(fset, "", expr, 0)
	if err != nil {
		return nil, nil, false
	}
	for {
		switch x := e.(type) {
		case *goast.ParenExpr:
			e = x.X
		case *goast.SelectorExpr:
			e = x.X
		case *goast.CallExpr:
			e = x.Fun
		case *goast.Ident:
			return x, fset, true
		default:
			return nil, nil, false
		}
	}
}
