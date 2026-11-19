//go:build qudy || generate

package typecheck

import (
	"bytes"
	"fmt"

	parser "github.com/a-h/templ/parser/v2"
)

//go:generate qudy -runtime -emit w.emit -o checkfile_qudy_gen.go checkfile_qudy.go

// checkFileEmitter collects the text of one type check file.
type checkFileEmitter struct {
	out bytes.Buffer
}

// emit adds a run of output lines to the file's text.
func (w *checkFileEmitter) emit(format string, args ...any) {
	fmt.Fprintf(&w.out, format, args...)
}

// emitCheckFile writes the Go file that stands for a templ file during the
// type check: the templ file's own Go code, and one function without a
// body per template. A line directive before each piece gives its location in
// the templ file, so the compiler reports an error there.
//
//	package main
//
//	/*line page.templ:3:1*/import "github.com/bilus/bennu"
//
//	func /*line page.templ:5:7*/page(lv bennu.Ctx, c *Counter) {}
func (w *checkFileEmitter) emitCheckFile(s Source) {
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
			//`func ~{at.lineDirective()}~{n.Expression.Value} {}
		}
	}
}
