package info

import (
	"slices"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
)

// Package holds the templ files of one directory.
type Package struct {
	dir   string
	files []TemplFile
	index *typecheck.Index // of the whole module; nil in a zero Package
	// handlers holds the module's handler attributes as the templ files
	// wrote them. A rewrite changes an attribute's text afterwards, so
	// this fact cannot be read from the node again.
	handlers handlers
	calls    map[*parser.TemplElementExpression]TemplateCall
}

// Dir returns the package's directory.
func (p *Package) Dir() string {
	return p.dir
}

// Files returns the package's templ files, sorted by name.
func (p *Package) Files() []TemplFile {
	return slices.Clone(p.files)
}

// LookupTemplate describes a template of the loaded module. It reports false
// for a node that the load did not see.
func (p *Package) LookupTemplate(n *parser.HTMLTemplate) (Template, bool) {
	if p.index == nil {
		return Template{}, false
	}
	sig, ok := p.index.Signature(n)
	if !ok {
		return Template{}, false
	}
	return newTemplate(sig), true
}

// LookupHandler describes a handler attribute of the loaded module. It reports
// false for any other attribute.
func (p *Package) LookupHandler(a *parser.ExpressionAttribute) (Handler, bool) {
	h, ok := p.handlers.byAttribute[a]
	return h, ok
}

// LookupHandlers returns the handlers of a template's handler attributes, in the
// order of the markup.
func (p *Package) LookupHandlers(t *parser.HTMLTemplate) []Handler {
	return slices.Clone(p.handlers.byTemplate[t])
}

// LookupTemplateCall describes a call of a template of the caller's
// package. It reports false for any other call.
func (p *Package) LookupTemplateCall(n *parser.TemplElementExpression) (TemplateCall, bool) {
	c, ok := p.calls[n]
	return c, ok
}
