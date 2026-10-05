// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

// packageTemplates loads the package's live templates, as the transforms leave them.
func packageTemplates(pkg gosrc.Package) (templsrc.Package, error) {
	parse := func(path string) (*parser.TemplateFile, error) { return parseTemplate(path, pkg) }
	return templsrc.Load(pkg.Path, parse)
}

// renameState replaces the name from with to in a state expression.
func renameState(expr, from, to string) (string, error) {
	if expr == "" || from == to {
		return expr, nil
	}
	return gosrc.ReplaceIdent(expr, from, to)
}
