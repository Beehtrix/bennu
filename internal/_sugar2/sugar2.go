// Package sugar2 is a sketch of the sugar transform: it finds the sites first and rewrites them after.
package sugar2

import (
	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

// LATER:
// TODO: Two handlers of one element that give one parameter different values.
// addValues rejects the second handler's value whatever its value is.

// Sugar rewrites every handler attribute of the file's live templates.
func Sugar(tf *parser.TemplateFile, pkg gosrc.Package, _ formstruct.Structs) error {
	templates, err := parseLiveTemplates(tf, pkg)
	if err != nil {
		return err
	}
	for _, t := range templates {
		lv := t.LvParam()
		for _, h := range t.Handlers() {
			call, err := parseEventHandlerCall(t, h.Expr())
			if err != nil {
				return err
			}
			if err := h.addValues(call.Method(), newValueAttributes(skipCtx(call.Args()))); err != nil {
				return err
			}
			h.set(onCall(lv, call.Method()))
		}
	}
	return nil
}

// skipCtx returns the arguments that send values: every one but the method's bennu.Ctx.
func skipCtx(args []arg) []arg {
	var values []arg
	for _, a := range args {
		if !templsrc.IsCtx(a.Param) {
			values = append(values, a)
		}
	}
	return values
}

// newValueAttributes returns a phx-value attribute for each argument, under its parameter's name.
func newValueAttributes(args []arg) []*parser.ExpressionAttribute {
	var attrs []*parser.ExpressionAttribute
	for _, a := range args {
		attrs = append(attrs, newValueAttribute(a.Param.Name, a.Value))
	}
	return attrs
}

// newValueAttribute returns the phx-value attribute that sends an argument under a parameter's name.
func newValueAttribute(name, value string) *parser.ExpressionAttribute {
	return &parser.ExpressionAttribute{
		Key:        parser.ConstantAttributeKey{Name: valueKey(name)},
		Expression: parser.Expression{Value: value},
	}
}
