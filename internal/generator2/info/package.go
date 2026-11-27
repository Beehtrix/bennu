package info

import (
	"slices"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
)

// Package contains the information about a single package containing .templ files.
type Package struct {
	dir        string
	files      []TemplFile
	decls      *typecheck.Declarations
	defs       *typecheck.Definitions
	attributes attributes
	calls      map[*parser.TemplElementExpression]TemplateCall
}

// Dir returns the package's directory.
func (p *Package) Dir() string {
	return p.dir
}

// Files returns the package's templ files, sorted by name.
func (p *Package) Files() []TemplFile {
	return slices.Clone(p.files)
}

// LookupTemplate returns information about a type-checked template.
func (p *Package) LookupTemplate(n *parser.HTMLTemplate) (Template, bool) {
	if p.decls == nil {
		return Template{}, false
	}
	decl, ok := p.decls.LookupFunctionDecl(n)
	if !ok {
		return Template{}, false
	}
	templ, ok := newTemplDecl(decl)
	if !ok {
		return Template{}, false
	}
	return newTemplate(templ), true
}

// LookupAttribute returns information about an attribute whose value is an expression.
func (p *Package) LookupAttribute(a *parser.ExpressionAttribute) (Attribute, bool) {
	found, ok := p.attributes.byAttribute[a]
	return found, ok
}

// LookupHandler returns information about an event handler attribute, such as phx-click.
func (p *Package) LookupHandler(a *parser.ExpressionAttribute) (Handler, bool) {
	h, ok := p.attributes.byAttribute[a].(HandlerAttribute)
	return h.handler, ok
}

// LookupHandlers returns all event handlers found in a template, in the same
// order they appear in the template's source code.
func (p *Package) LookupHandlers(t *parser.HTMLTemplate) []Handler {
	return slices.Clone(p.attributes.handlers[t])
}

// LookupExpression returns information about a type-checked expression.
func (p *Package) LookupExpression(e *parser.Expression) (Expression, bool) {
	if p.defs == nil {
		return Expression{}, false
	}
	checked, ok := p.defs.LookupExpression(e)
	if !ok {
		return Expression{}, false
	}
	return newExpression(checked), true
}

// LookupTemplateCall returns information about a call to a template.
func (p *Package) LookupTemplateCall(n *parser.TemplElementExpression) (TemplateCall, bool) {
	c, ok := p.calls[n]
	return c, ok
}
