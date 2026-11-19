package info

import (
	"go/ast"
	goparser "go/parser"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
)

// Template describes one template function.
type Template struct {
	name   string
	params string
	live   bool
}

// newTemplate collects info about a template.
//
//	page(lv bennu.Ctx, c *Counter)
//	^^^^ ^^^^^^^^^^^^^^^^^^^^^^^^
//	name params
func newTemplate(t *parser.HTMLTemplate) Template {
	name, rest, _ := strings.Cut(t.Expression.Value, "(")
	if end := strings.LastIndexByte(rest, ')'); end >= 0 {
		rest = rest[:end]
	}
	return Template{name: strings.TrimSpace(name), params: rest, live: startsWithCtx(rest)}
}

// Name returns the template's name.
func (t Template) Name() string {
	return t.name
}

// Params returns the parameter list's text, without its parentheses.
func (t Template) Params() string {
	return t.params
}

// IsLive reports whether the template's first parameter is a bennu.Ctx.
func (t Template) IsLive() bool {
	return t.live
}

// startsWithCtx reports whether the first parameter has the type
// bennu.Ctx, as written.
func startsWithCtx(params string) bool {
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
