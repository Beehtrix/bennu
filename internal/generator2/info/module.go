package info

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
)

// Module holds the packages under a single directory, typically a project root.
type Module struct {
	pkgs []*Package
}

// Load parses the templ files of dir and of every directory below it,
// recursively. Each directory with a templ file gives one package.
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
		p.add(File{path: path, tree: tree})
	}
	return p, nil
}
