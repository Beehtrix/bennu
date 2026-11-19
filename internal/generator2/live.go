package generator2

import (
	"go/ast"
	"go/format"
	goparser "go/parser"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
)

// liveFile returns the Go source with a tree function for each live
// template of the file, or nil for a file without one.
func liveFile(tf *parser.TemplateFile) ([]byte, error) {
	w := &codeEmitter{}
	w.emitHeader(tf.Package.Expression.Value)
	live := false
	for _, n := range tf.Nodes {
		t, ok := n.(*parser.HTMLTemplate)
		if !ok || !isLive(t) {
			continue
		}
		var err error
		markup := qudyCapture(func() { err = w.emitMarkup(t.Children) })
		if err != nil {
			return nil, err
		}
		name, params := signature(t)
		w.emitTreeFunc(name, params, markup)
		live = true
	}
	if !live {
		return nil, nil
	}
	return format.Source(w.out.Bytes())
}

// signature splits a template's signature into its name and the text of
// its parameters.
//
//	page(lv bennu.Ctx, c *Counter)
//	^^^^ ^^^^^^^^^^^^^^^^^^^^^^^^
//	name params
func signature(t *parser.HTMLTemplate) (name, params string) {
	name, rest, _ := strings.Cut(t.Expression.Value, "(")
	if end := strings.LastIndexByte(rest, ')'); end >= 0 {
		rest = rest[:end]
	}
	return strings.TrimSpace(name), rest
}

// isLive reports whether the template's first parameter has the type
// bennu.Ctx, as written.
func isLive(t *parser.HTMLTemplate) bool {
	_, params := signature(t)
	expr, err := goparser.ParseExpr("func(" + params + ")")
	if err != nil {
		return false
	}
	fields := expr.(*ast.FuncType).Params.List
	if len(fields) == 0 {
		return false
	}
	sel, ok := fields[0].Type.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "bennu" && sel.Sel.Name == "Ctx"
}
