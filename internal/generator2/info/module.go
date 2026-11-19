package info

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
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

// Load parses and type checks the templ files of dir and of every directory
// below it. Each directory with a templ file gives one package. The directory
// must stand in a Go module.
func Load(dir string) (*Module, error) {
	files, err := parseFiles(dir)
	if err != nil {
		return nil, err
	}
	index, err := buildIndex(files)
	if err != nil {
		return nil, err
	}
	if err := unsupportedTemplates(files, index); err != nil {
		return nil, err
	}
	return &Module{pkgs: newPackages(files, index)}, nil
}

// Packages returns the module's packages.
func (m *Module) Packages() []*Package {
	return slices.Clone(m.pkgs)
}

// parseFiles parses every templ file of dir and of the directories below it.
func parseFiles(dir string) ([]File, error) {
	var files []File
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".templ") {
			return err
		}
		tree, err := parser.Parse(path)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		files = append(files, File{path: path, tree: tree})
		return nil
	})
	return files, err
}

// buildIndex type checks the templ files and returns their index, or the files'
// compile errors as one error.
func buildIndex(files []File) (*typecheck.Index, error) {
	sources := make([]typecheck.Source, len(files))
	for i, f := range files {
		sources[i] = typecheck.Source{Path: f.path, Tree: f.tree}
	}
	index, err := typecheck.BuildIndex(sources)
	if err != nil {
		return nil, err
	}
	if errs := index.Errors(); len(errs) > 0 {
		return nil, joinCompileErrors(errs)
	}
	return index, nil
}

// unsupportedTemplates returns one error per live template that bennu
// generates no code for: one with type parameters, its own or its
// receiver type's.
func unsupportedTemplates(files []File, index *typecheck.Index) error {
	var errs []error
	for _, f := range files {
		for _, n := range f.tree.Nodes {
			t, ok := n.(*parser.HTMLTemplate)
			if !ok {
				continue
			}
			sig, ok := index.Signature(t)
			if !ok || !sig.Generic || !newTemplate(sig).IsLive() {
				continue
			}
			// TODO(bilus): Add support for generic state types.
			line := t.Expression.Range.From.Line + 1
			errs = append(errs, fmt.Errorf("%s:%d: the live template %s has type parameters, which bennu does not support; use concrete types", f.path, line, sig.Name))
		}
	}
	return errors.Join(errs...)
}

// newPackages returns one package per directory of the files, sorted by
// directory, each with its files sorted by path.
func newPackages(files []File, index *typecheck.Index) []*Package {
	byDir := map[string][]File{}
	for _, f := range files {
		dir := filepath.Dir(f.path)
		byDir[dir] = append(byDir[dir], f)
	}
	var pkgs []*Package
	for _, dir := range slices.Sorted(maps.Keys(byDir)) {
		inDir := byDir[dir]
		slices.SortFunc(inDir, func(a, b File) int { return strings.Compare(a.path, b.path) })
		pkgs = append(pkgs, &Package{dir: dir, files: inDir, index: index})
	}
	return pkgs
}

// joinCompileErrors joins the compile errors, adding location info, example:
//
//	page.templ:5: undefined: Missing
//	page.templ:10: other declaration of a
func joinCompileErrors(errs []typecheck.Error) error {
	joined := make([]error, len(errs))
	for i, e := range errs {
		joined[i] = fmt.Errorf("%s:%d: %s", e.Path, e.Line, e.Msg)
	}
	return errors.Join(joined...)
}
