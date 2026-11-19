package info

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
)

// Module holds the packages under a single directory, typically a project root.
type Module struct {
	pkgs []*Package
}

// Load parses and type checks the templ files of dir and of every
// directory below it. Each directory with a templ file gives one package.
// The directory must stand in a Go module.
func Load(dir string) (*Module, error) {
	m := &Module{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		p, err := loadPackage(path)
		if err != nil {
			return err
		}
		if len(p.files) > 0 {
			m.pkgs = append(m.pkgs, p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := m.describeTemplates(); err != nil {
		return nil, err
	}
	return m, nil
}

// Packages returns the module's packages.
func (m *Module) Packages() []*Package {
	return slices.Clone(m.pkgs)
}

// loadPackage parses the templ files that in a single dir.
func loadPackage(dir string) (*Package, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	p := &Package{dir: dir, templates: map[*parser.HTMLTemplate]Template{}}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".templ") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		tree, err := parser.Parse(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		p.files = append(p.files, File{path: path, tree: tree})
	}
	return p, nil
}

// describeTemplates type checks every templ file of the module and records
// each template under its node. It returns the compile errors of the templ
// files as one error.
func (m *Module) describeTemplates() error {
	var sources []typecheck.Source
	for _, p := range m.pkgs {
		for _, f := range p.files {
			sources = append(sources, typecheck.Source{Path: f.path, Tree: f.tree})
		}
	}
	index, err := typecheck.BuildIndex(sources)
	if err != nil {
		return err
	}
	if errs := index.Errors(); len(errs) > 0 {
		return compileError(errs)
	}
	for _, p := range m.pkgs {
		for _, f := range p.files {
			for _, n := range f.tree.Nodes {
				t, ok := n.(*parser.HTMLTemplate)
				if !ok {
					continue
				}
				sig, ok := index.Signature(t)
				if !ok {
					return fmt.Errorf("%s: internal error: the type check has no signature for the template %s", f.path, t.Expression.Value)
				}
				p.templates[t] = newTemplate(t, sig)
			}
		}
	}
	return nil
}

// compileError joins the compile errors, one per line, each at its place.
//
//	page.templ:5: undefined: Missing
func compileError(errs []typecheck.Error) error {
	joined := make([]error, len(errs))
	for i, e := range errs {
		joined[i] = fmt.Errorf("%s:%d: %s", e.Path, e.Line, e.Msg)
	}
	return errors.Join(joined...)
}
