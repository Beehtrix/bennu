//go:build qudy || generate

package typecheck

import (
	"fmt"
	"go/ast"

	parser "github.com/a-h/templ/parser/v2"
)

//go:generate qudy -runtime -emit emitOutsideCapture -o checkfile_qudy_gen.go checkfile_qudy.go

// emitCheckFile writes the type check file of one templ file. If `definitions`
// is true, it writes the code to type-check the template's definitions,
// otherwise only the declarations are type-checked.
//
//	package main
//
//	/*line page.templ:3:1*/import "github.com/bilus/bennu"
//
//	func /*line page.templ:5:7*/page(lv bennu.Ctx, c *Counter) {
//		func(any, ...error) {}(/*line page.templ:6:8*/c.Count)
//	}
func emitCheckFile(s Source, definitions bool) {
	//`~{s.Tree.Package.Expression.Value}
	for _, n := range s.Tree.Nodes {
		switch n := n.(type) {
		case *parser.TemplateFileGoExpression:
			at := locationOf(s.Path, n.Expression)
			//`
			//`~{at.lineDirective()}~{n.Expression.Value}
		case *parser.HTMLTemplate:
			at := locationOf(s.Path, n.Expression)
			//`
			//`func ~{at.lineDirective()}~{n.Expression.Value} {
			if definitions {
				for _, e := range collectExpressions(n) {
					at := locationOf(s.Path, *e.expr)
					switch {
					case e.isStatement():
						//`	~{at.lineDirective()}~{e.expr.Value}
					case e.handler:
						//`	_ = ~{at.lineDirective()}~{e.expr.Value}
					default:
						// A call's arguments may be the results of one call, so
						// this accepts a value alone and a value with an error.
						// The parameters repeat those of the witness that the
						// generated code passes the value to, such as
						// templ.JoinStringErrs. The two must change together.
						//`	func(any, ...error) {}(~{at.lineDirective()}~{e.expr.Value})
					}
				}
			}
			//`}
		}
	}
}

// unwrapExpression returns the template's expression inside its statement
// of the check file. emitCheckFile writes one of three forms:
//
//	c.Inc(lv)                          a handler that is a call
//	_ = c.Inc                          any other handler
//	func(any, ...error) {}(c.Count)    a value
func unwrapExpression(stmt ast.Stmt, e bodyExpression) (ast.Expr, bool) {
	switch stmt := stmt.(type) {
	case *ast.ExprStmt:
		if e.handler {
			return stmt.X, true
		}
		call, ok := stmt.X.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return nil, false
		}
		return call.Args[0], true
	case *ast.AssignStmt:
		if len(stmt.Rhs) != 1 {
			return nil, false
		}
		return stmt.Rhs[0], true
	}
	return nil, false
}

func emitOutsideCapture(format string, args ...any) {
	panic(fmt.Sprintf("typecheck: output outside qudyCapture: "+format, args...))
}
