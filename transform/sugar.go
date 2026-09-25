// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform

import (
	"fmt"
	"path"
	"reflect"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/a-h/templ/parser/v2/visitor"
	"github.com/bilus/live-templ/gosrc"
	"github.com/bilus/live-templ/live"
)

// Sugar writes the ctx into a handler attribute and a component call without one.
func Sugar() Transform {
	return newTransform("sugar", func(tf *parser.TemplateFile) error {
		ctxs := ctxParams(tf)
		ctx := ""
		v := visitor.New()
		walkTemplate := v.HTMLTemplate
		v.HTMLTemplate = func(n *parser.HTMLTemplate) error {
			name, _ := signature(n.Expression.Value)
			ctx = ctxs[name]
			return walkTemplate(n)
		}
		walkAttribute := v.ExpressionAttribute
		v.ExpressionAttribute = func(n *parser.ExpressionAttribute) error {
			if ctx != "" && isHandlerKey(n.Key.String()) && !isOnCall(n.Expression.Value) {
				n.Expression.Value = fmt.Sprintf("%s.On(%s, %s)", livePkgName, ctx, n.Expression.Value)
			}
			return walkAttribute(n)
		}
		walkCall := v.TemplElementExpression
		v.TemplElementExpression = func(n *parser.TemplElementExpression) error {
			if ctx != "" {
				n.Expression.Value = withCtx(n.Expression.Value, ctx, ctxs)
			}
			return walkCall(n)
		}
		return tf.Visit(v)
	})
}

var (
	livePkgName = path.Base(reflect.TypeOf(live.App{}).PkgPath())
	ctxTypeName = reflect.TypeOf(live.Ctx{}).Name()
)

// ctxParams returns the ctx parameter's name of each live template in the file.
func ctxParams(tf *parser.TemplateFile) map[string]string {
	ctxs := map[string]string{}
	for _, n := range tf.Nodes {
		t, ok := n.(*parser.HTMLTemplate)
		if !ok {
			continue
		}
		name, params := signature(t.Expression.Value)
		if len(params) > 0 && params[0].Type.Pkg == livePkgName && params[0].Type.Name == ctxTypeName {
			ctxs[name] = params[0].Name
		}
	}
	return ctxs
}

// signature splits a template's signature into its name and its parameters.
func signature(text string) (string, []gosrc.Param) {
	name, rest, ok := strings.Cut(text, "(")
	if !ok {
		return strings.TrimSpace(text), nil
	}
	params, err := gosrc.ParseParams(strings.TrimSuffix(strings.TrimSpace(rest), ")"))
	if err != nil {
		return strings.TrimSpace(name), nil
	}
	return strings.TrimSpace(name), params
}

// isHandlerKey reports whether an attribute key names a handler.
func isHandlerKey(key string) bool {
	return strings.HasPrefix(key, "phx-") && !strings.HasPrefix(key, "phx-value-")
}

// isOnCall reports whether an expression is a live.On call.
func isOnCall(expr string) bool {
	call, err := gosrc.ParseCall(expr)
	return err == nil && call.Fun == livePkgName+".On"
}

// withCtx returns the call with the ctx as its first argument.
func withCtx(expr, ctx string, ctxs map[string]string) string {
	call, err := gosrc.ParseCall(expr)
	if err != nil || ctxs[call.Fun] == "" {
		return expr
	}
	if len(call.Args) > 0 {
		first := strings.TrimSpace(call.Args[0])
		if first == ctx || strings.HasPrefix(first, ctx+".WithID(") {
			return expr
		}
	}
	open := strings.IndexByte(expr, '(')
	if len(call.Args) == 0 {
		return expr[:open+1] + ctx + expr[open+1:]
	}
	return expr[:open+1] + ctx + ", " + expr[open+1:]
}
