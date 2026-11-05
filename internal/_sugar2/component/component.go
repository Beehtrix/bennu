// Package component finds and rewrites live component calls in a template.
package component

import (
	"fmt"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/_sugar2/gocode"
	"github.com/bilus/bennu/internal/_sugar2/path"
	"github.com/bilus/bennu/internal/_sugar2/scope"
	"github.com/bilus/bennu/internal/gosrc"
)

// Component holds a live component call and its state argument's path.
type Component struct {
	node  *parser.TemplElementExpression
	Scope *scope.Scope
	Path  path.Path // the state argument's fields, none for the state itself
}

// Parse returns the call as a component when it has two or more arguments, the first lv or lv.WithID(x).
// A second argument without a field path from the template's state is an error.
func Parse(n *parser.TemplElementExpression, sc *scope.Scope) (Component, bool, error) {
	call, err := gosrc.ParseCall(n.Expression.Value)
	if err != nil || len(call.Args) < 2 {
		return Component{}, false, nil
	}
	lv, _ := sc.Find(scope.Context(nil))
	if !liveCtx(call.Args[0], lv.Name) {
		return Component{}, false, nil
	}
	root, fields, ok := gocode.FieldPath(call.Args[1], sc)
	if !ok || root.Kind != scope.State {
		return Component{}, false, fmt.Errorf("@%s: %s is not a field path from %s, so no id can name it", call.Fun, call.Args[1], stateName(sc))
	}
	return Component{node: n, Scope: sc, Path: fields}, true, nil
}

// stateName returns the name of the template's state parameter, or "the template's state".
func stateName(sc *scope.Scope) string {
	state, ok := sc.Find(func(sym scope.Symbol) bool { return sym.Kind == scope.State })
	if !ok {
		return "the template's state"
	}
	return state.Name
}

// liveCtx reports whether an argument is lv, or lv.WithID with one argument.
func liveCtx(arg, lv string) bool {
	if arg == lv {
		return true
	}
	call, err := gosrc.ParseCall(arg)
	return err == nil && call.Fun == lv+".WithID" && len(call.Args) == 1
}

// Expr returns the call as written, such as child(lv, &b.Left).
func (c Component) Expr() string {
	return c.node.Expression.Value
}

// update replaces the call with expr.
func (c Component) update(expr string) {
	c.node.Expression.Value = expr
}

// Desugar writes the state's path on lv, keeping a written WithID after it.
func (c Component) Desugar() {
	lv, _ := c.Scope.Find(scope.Context(nil))
	c.update(gosrc.EditCallArg(c.Expr(), 0, func(_ gosrc.Call, first string) string {
		return path.Generate(lv.Name, c.Path) + strings.TrimPrefix(first, lv.Name)
	}))
}
