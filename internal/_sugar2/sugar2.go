// Package sugar2 TODO
package sugar2

import (
	"errors"
	"fmt"
	"slices"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/_sugar2/gocode"
	"github.com/bilus/bennu/internal/_sugar2/scope"
	"github.com/bilus/bennu/internal/_sugar2/template"
	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
)

// Sugar rewrites forms and handler attributes in the file's live templates.
func Sugar(tf *parser.TemplateFile, pkg gosrc.Package, structs formstruct.Structs) error {
	info := gocode.New(pkg, structs)
	templates, err := template.Parse(tf, info)
	if err != nil {
		return err
	}
	var errs []error
	for _, t := range templates {
		errs = append(errs, t.Errors()...)
		for _, h := range t.Handlers() {
			if err := h.Desugar(info); err != nil {
				errs = append(errs, err)
			}
		}
		for _, in := range t.Inputs() {
			in.Desugar()
		}
		for _, f := range t.Forms() {
			f.Desugar()
		}
		for _, c := range t.Components() {
			c.Desugar()
		}
		if err := declareUndeclaredSymbols(t); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func declareUndeclaredSymbols(t *template.Template) error {
	for _, sym := range slices.Backward(undeclaredSymbols(t.Scope())) {
		if sym.Kind != scope.Ctx {
			return fmt.Errorf("unsupported symbol kind %d", sym.Kind)
		}
		code := parser.GoCode{
			Expression: parser.Expression{
				Value: generateCtxDeclaration(sym, lvParam(t)),
			},
			TrailingSpace: parser.SpaceVertical,
		}
		t.Prepend(&code)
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

func lvParam(templ *template.Template) string {
	symbol, ok := templ.Scope().Find(scope.Context(nil))
	if !ok {
		panic("template function has no ctx parameter")
	}
	return symbol.Name
}
