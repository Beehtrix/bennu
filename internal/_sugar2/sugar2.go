// Package sugar2 is a sketch of the sugar transform that locates rewrite sites before changing them.
package sugar2

import (
	"slices"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/_sugar2/scope"
	"github.com/bilus/bennu/internal/_sugar2/template"
	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

// LATER:
// TODO: Two handlers of one element that give one parameter different values.
// addValues rejects the second handler's value whatever its value is.

// Sugar rewrites forms and handler attributes in the file's live templates.
func Sugar(tf *parser.TemplateFile, pkg gosrc.Package, structs formstruct.Structs) error {
	templates, err := template.Parse(tf, pkg)
	if err != nil {
		return err
	}
	for _, t := range templates {
		lvParam := lvParam(t)
		for _, h := range t.Handlers() {
			call, err := parseEventHandlerCall(h.Expr(), h.Scope, pkg)
			if err != nil {
				return err
			}
			key, err := handlerKey(h, call.method)
			if err != nil {
				return err
			}
			if err := h.AddValues(call.method, newValueAttributes(skipCtx(call.args))); err != nil {
				return err
			}
			h.Update(generateEventHandler(receiverContext(h, call.method, pkg, lvParam), key, call.method))
		}
		for _, in := range t.Inputs() {
			text, ok, err := inputText(in, pkg, structs)
			if err != nil {
				return err
			}
			if ok {
				in.Update(text)
			}
		}
		// Rewrite forms after handlers and inputs, since both need the form's original for expression.
		for _, f := range t.Forms() {
			if err := checkFormForField(f, pkg, structs); err != nil {
				return err
			}
			f.Update(generateFormForField(lvParam, f.Field()))
		}
		for _, sym := range slices.Backward(undeclaredSymbols(t.Scope())) {
			if sym.Kind != scope.Ctx {
				panic("unsupported symbol kind")
			}
			t.Prepend(goCode(generateCtxDeclaration(sym, lvParam)))
		}
	}
	return nil
}

// undeclaredSymbols collects symbols awaiting declaration by the sugar in this scope and its enclosing scopes.
func undeclaredSymbols(sc *scope.Scope) []scope.Symbol {
	var syms []scope.Symbol
	sc.Walk(func(sc *scope.Scope) {
		for _, sym := range sc.Symbols() {
			if sym.Undeclared {
				syms = append(syms, sym)
			}
		}
	})
	return syms
}

// goCode puts the text in a code node on its own line.
func goCode(text string) *parser.GoCode {
	return &parser.GoCode{Expression: parser.Expression{Value: text}, TrailingSpace: parser.SpaceVertical}
}

// skipCtx selects the arguments that send values, leaving out the method's bennu.Ctx.
func skipCtx(args []arg) []arg {
	var values []arg
	for _, a := range args {
		if !templsrc.IsCtx(a.Param) {
			values = append(values, a)
		}
	}
	return values
}

// newValueAttributes creates a phx-value attribute for each argument, named after its parameter.
func newValueAttributes(args []arg) []*parser.ExpressionAttribute {
	var attrs []*parser.ExpressionAttribute
	for _, a := range args {
		attrs = append(attrs, newValueAttribute(a.Param.Name, a.Value))
	}
	return attrs
}

// newValueAttribute creates a phx-value attribute that sends an argument using its parameter's name.
func newValueAttribute(name, value string) *parser.ExpressionAttribute {
	return &parser.ExpressionAttribute{
		Key:        parser.ConstantAttributeKey{Name: generateValueAttrName(name)},
		Expression: parser.Expression{Value: value},
	}
}

func lvParam(templ template.Template) string {
	symbol, ok := templ.Scope().Find(func(s scope.Symbol) bool {
		return s.Kind == scope.Ctx
	})
	if !ok {
		panic("template function has no ctx parameter")
	}
	return symbol.Name
}
