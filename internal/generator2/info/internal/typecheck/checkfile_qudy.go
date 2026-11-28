//go:build qudy || generate

package typecheck

import (
	"fmt"
	"go/ast"
	"slices"

	parser "github.com/a-h/templ/parser/v2"
)

//go:generate qudy -runtime -emit emitOutsideCapture -o checkfile_qudy_gen.go checkfile_qudy.go

// emitCheckFile writes the type check file of one templ file. If `definitions`
// is true, it writes the code to type-check the template's definitions,
// otherwise only the declarations are type-checked.
//
//	package main
//
//	import "github.com/a-h/templ"
//
//	/*line page.templ:3:1*/import "github.com/bilus/bennu"
//
//	func /*line page.templ:5:7*/page(lv bennu.Ctx, c *Counter) {
//		func(any, ...error) {}(/*line page.templ:6:8*/c.Count)
//	}
func emitCheckFile(s Source, definitions bool) {
	//`~{s.Tree.Package.Expression.Value}
	if !importsTempl(s) {
		// templ always inserts the imports into the generated .go, so a templ file may
		// use it without an implicit import.
		//`
		//`import "github.com/a-h/templ"
	}
	for _, n := range s.Tree.Nodes {
		switch n := n.(type) {
		case *parser.TemplateFileGoExpression:
			at := locationOf(s.Path, n.Expression)
		//`
		//`~{at.lineDirective()}~{n.Expression.Value}
		case *parser.CSSTemplate:
			emitCSSDecl(s.Path, n, definitions)
		case *parser.ScriptTemplate:
			at := locationOf(s.Path, n.Name)
			//`
			//`func ~{at.lineDirective()}~{n.Name.Value}(~{n.Parameters.Value}) templ.ComponentScript { return templ.ComponentScript{} }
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
					case e.kind == handlerExpression:
					//`	_ = ~{at.lineDirective()}~{e.expr.Value}
					case e.kind == classExpression:
					// templ's own file holds the items in this form.
					//`	_ = []any{~{at.lineDirective()}~{e.expr.Value}}
					case e.kind == styleExpression:
					// templ passes the values to a function with these
					// parameters, SanitizeStyleAttributeValues.
					//`	func(...any) {}(~{at.lineDirective()}~{e.expr.Value})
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

// emitCSSDecl writes the function of a css declaration.
//
//	func /*line page.templ:3:5*/bar(px int) templ.CSSClass {
//		func(any, ...error) {}(/*line page.templ:4:12*/fmt.Sprintf("%dpx", px))
//		return nil
//	}
func emitCSSDecl(path string, n *parser.CSSTemplate, definitions bool) {
	at := locationOf(path, n.Expression)
	//`
	//`func ~{at.lineDirective()}~{n.Expression.Value} templ.CSSClass {
	if definitions {
		for _, p := range n.Properties {
			if e, ok := p.(*parser.ExpressionCSSProperty); ok && e.Value != nil {
				at := locationOf(path, e.Value.Expression)
				//`	func(any, ...error) {}(~{at.lineDirective()}~{e.Value.Expression.Value})
			}
		}
	}
	//`	return nil
	//`}
}

// importsTempl reports whether the templ file imports templ's package under
// the name templ.
func importsTempl(s Source) bool {
	return slices.ContainsFunc(s.Imports(), func(i Import) bool {
		return i.Path == "github.com/a-h/templ" && (i.Name == "" || i.Name == "templ")
	})
}

// unwrapExpression returns the template's expression inside its statement
// of the check file. emitCheckFile writes one of five forms:
//
//	c.Inc(lv)                          a handler that is a call
//	_ = c.Inc                          any other handler
//	func(any, ...error) {}(c.Count)    a value
//	_ = []any{"card", c.Class}         a list of classes
//	func(...any) {}("color:red", m)    a list of styles
//
// For a list it returns the expression that holds the items.
func unwrapExpression(stmt ast.Stmt, e uncheckedExpression) (ast.Expr, bool) {
	switch stmt := stmt.(type) {
	case *ast.ExprStmt:
		if e.kind == handlerExpression || e.kind == styleExpression {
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
