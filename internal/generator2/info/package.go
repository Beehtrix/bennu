package info

import (
	"slices"

	parser "github.com/a-h/templ/parser/v2"
)

// Package holds the templ files of one directory.
type Package struct {
	dir       string
	files     []File
	templates map[*parser.HTMLTemplate]Template
}

// Dir returns the package's directory.
func (p *Package) Dir() string {
	return p.dir
}

// Files returns the package's templ files, sorted by name.
func (p *Package) Files() []File {
	return slices.Clone(p.files)
}

// Template describes a template of the package. It reports false for any
// other node.
func (p *Package) Template(n *parser.HTMLTemplate) (Template, bool) {
	t, ok := p.templates[n]
	return t, ok
}
