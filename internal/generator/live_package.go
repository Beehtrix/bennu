// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
	"github.com/bilus/bennu/internal/transform"
)

// livePackage is a directory's Go package and its templ files, as the transforms leave them.
type livePackage struct {
	pkg       gosrc.Package
	templates templsrc.Package
}

func newLivePackage(pkg gosrc.Package, templates templsrc.Package) livePackage {
	return livePackage{pkg: pkg, templates: templates}
}

// loadLivePackage scans dir's Go package, then loads its templ files with the transforms applied.
func loadLivePackage(dir string, names *gosrc.Names) (livePackage, error) {
	pkg, err := gosrc.Parse(dir, names)
	if err != nil {
		return livePackage{}, fmt.Errorf("%s: %w", dir, err)
	}
	templates, err := templsrc.Load(dir, func(tf *parser.TemplateFile) error { return transform.ApplyAll(tf, pkg) })
	if err != nil {
		return livePackage{}, err
	}
	return newLivePackage(pkg, templates), nil
}
