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
		return zeroTemplate, false
	}
	decl, ok := p.decls.LookupFunctionDecl(n)
	if !ok {
		return zeroTemplate, false
	}
	templ, ok := newTemplDecl(decl)
	if !ok {
		return zeroTemplate, false
	}
	return newTemplate(templ), true
}

// LookupAttribute returns information about an attribute whose value is an expression.
func (p *Package) LookupAttribute(a *parser.ExpressionAttribute) (Attribute, bool) {
	found, ok := p.attributes.byAttribute[a]
	return found, ok
}

// LookupHandlers returns all handler attributes found in a template, in the
// same order they appear in the template's source code.
func (p *Package) LookupHandlers(t *parser.HTMLTemplate) []HandlerAttribute {
	return slices.Clone(p.attributes.handlers[t])
}

// LookupExpression returns information about a type-checked expression.
func (p *Package) LookupExpression(e *parser.Expression) (Expression, bool) {
	if p.defs == nil {
		return zeroExpression, false
	}
	checked, ok := p.defs.LookupExpression(e)
	if !ok {
		return zeroExpression, false
	}
	return newExpression(checked), true
}

// LookupTemplateCall returns information about a call to a template.
func (p *Package) LookupTemplateCall(n *parser.TemplElementExpression) (TemplateCall, bool) {
	c, ok := p.calls[n]
	return c, ok
}
