package info

import (
	"slices"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
)

// Package holds the templ files of one directory.
type Package struct {
	dir   string
	files []File
	index *typecheck.Index // of the whole module; nil in a zero Package
}

// Dir returns the package's directory.
func (p *Package) Dir() string {
	return p.dir
}

// Files returns the package's templ files, sorted by name.
func (p *Package) Files() []File {
	return slices.Clone(p.files)
}

// Template describes a template of the loaded module. It reports false
// for a node that the load did not see.
func (p *Package) Template(n *parser.HTMLTemplate) (Template, bool) {
	if p.index == nil {
		return Template{}, false
	}
	sig, ok := p.index.Signature(n)
	if !ok {
		return Template{}, false
	}
	return newTemplate(n, sig, p.index.Imports(n)), true
}
