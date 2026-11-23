//go:build qudy || generate

package typecheck

import (
	"fmt"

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
//		_ = /*line page.templ:6:8*/c.Count
//	}
func emitCheckFile(s Source, definitions bool) {
	//`~{s.Tree.Package.Expression.Value}
	for _, path := range s.CheckImports {
		//`
		//`import ~"path
	}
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
					if e.isStatement() {
						//`	~{at.lineDirective()}~{e.expr.Value}
					} else {
						//`	_ = ~{at.lineDirective()}~{e.expr.Value}
					}
				}
			}
			//`}
		}
	}
}

func emitOutsideCapture(format string, args ...any) {
	panic(fmt.Sprintf("typecheck: output outside qudyCapture: "+format, args...))
}
