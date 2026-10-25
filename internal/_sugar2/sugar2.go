// Package sugar2 sketches the sugar transform by finding the sites before rewriting them.
package sugar2

import (
	"slices"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/_sugar2/handler"
	"github.com/bilus/bennu/internal/_sugar2/scope"
	"github.com/bilus/bennu/internal/_sugar2/template"
	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

// LATER:
// TODO: Two handlers of one element that give one parameter different values.
// addValues rejects the second handler's value whatever its value is.

// Sugar rewrites the forms and the handler attributes of the file's live templates.
func Sugar(tf *parser.TemplateFile, pkg gosrc.Package, structs formstruct.Structs) error {
	templates, err := template.Parse(tf, pkg)
	if err != nil {
		return err
	}
	for _, t := range templates {
		lvParam := lvParam(t)
		for _, f := range t.Forms() {
			if err := checkFormForField(f, pkg, structs); err != nil {
				return err
			}
			f.Update(generateFormForField(lvParam, f.Field()))
		}
		handlers, err := t.Handlers()
		if err != nil {
			return err
		}
		for _, h := range handlers {
			if err := h.AddValues(newValueAttributes(skipCtx(h.Args()))); err != nil {
				return err
			}
			h.Set(generateEventHandler(receiverContext(h, pkg, lvParam), h.Method()))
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

// undeclaredSymbols returns the symbols the sugar still has to declare, from the scope and the ones around it.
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

// goCode returns a code node with the text, on a line of its own.
func goCode(text string) *parser.GoCode {
	return &parser.GoCode{Expression: parser.Expression{Value: text}, TrailingSpace: parser.SpaceVertical}
}

// skipCtx returns the arguments that send values, excluding the method's bennu.Ctx.
func skipCtx(args []handler.Arg) []handler.Arg {
	var values []handler.Arg
	for _, a := range args {
		if !templsrc.IsCtx(a.Param) {
			values = append(values, a)
		}
	}
	return values
}

// newValueAttributes returns one phx-value attribute per argument, using the parameter's name.
func newValueAttributes(args []handler.Arg) []*parser.ExpressionAttribute {
	var attrs []*parser.ExpressionAttribute
	for _, a := range args {
		attrs = append(attrs, newValueAttribute(a.Param.Name, a.Value))
	}
	return attrs
}

// newValueAttribute returns a phx-value attribute for sending an argument under a parameter's name.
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
