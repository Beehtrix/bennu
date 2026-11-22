package info

import (
	"errors"
	"fmt"
	"go/types"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/a-h/parse"
	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
)

// Module holds the packages under a single directory, typically a project root.
type Module struct {
	pkgs []*Package
}

// Load parses and type checks the templ files of dir and of every directory
// below it. Each directory with a templ file gives one package. The directory
// must stand in a Go module. Every path of the module is absolute.
func Load(dir string) (*Module, error) {
	// The type check places each error by the templ file's path, and the
	// compiler resolves a relative path against another directory.
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	files, err := parseFiles(dir)
	if err != nil {
		return nil, err
	}
	index, err := buildIndex(files)
	if err != nil {
		return nil, err
	}
	if err := validateSignatures(files, index); err != nil {
		return nil, err
	}
	return &Module{pkgs: newPackages(files, index, collectHandlers(files, index), collectTemplateCalls(files, index))}, nil
}

// Packages returns the module's packages.
func (m *Module) Packages() []*Package {
	return slices.Clone(m.pkgs)
}

// parseFiles parses every templ file of dir and of the directories below it.
func parseFiles(dir string) ([]TemplFile, error) {
	var files []TemplFile
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, templSuffix) {
			return err
		}
		tree, err := parser.Parse(path)
		if err != nil {
			return parseError(path, err)
		}
		files = append(files, TemplFile{path: path, tree: tree})
		return nil
	})
	return files, err
}

// parseError puts the path, and the place when templ's parser gives one,
// before a templ file's parse error.
//
//	page.templ:5:1: <div>: close tag not found
func parseError(path string, err error) error {
	var at parse.ParseError
	if errors.As(err, &at) {
		return fmt.Errorf("%s:%d:%d: %s", path, at.Pos.Line+1, at.Pos.Col+1, at.Msg)
	}
	return fmt.Errorf("%s: %w", path, err)
}

// buildIndex type checks the templ files and returns their index, or the files'
// compile errors as one error.
func buildIndex(files []TemplFile) (*typecheck.Index, error) {
	sources := make([]typecheck.Source, len(files))
	for i, f := range files {
		sources[i] = typecheck.Source{Path: f.path, Tree: f.tree, TemplGoPath: f.TemplGoPath(), ComponentPath: f.ComponentPath()}
	}
	index, err := typecheck.BuildIndex(sources)
	if err != nil {
		return nil, err
	}
	if err := index.Err(); err != nil {
		return nil, err
	}
	return index, nil
}

// validateSignatures returns the error of each template's signature that
// bennu rejects, at the place of the template's signature.
func validateSignatures(files []TemplFile, index *typecheck.Index) error {
	var errs []error
	for _, f := range files {
		for _, n := range f.tree.Nodes {
			t, ok := n.(*parser.HTMLTemplate)
			if !ok {
				continue
			}
			sig, ok := index.LookupSignature(t)
			if !ok {
				continue
			}
			if err := validateSignature(sig); err != nil {
				at := t.Expression.Range.From
				errs = append(errs, fmt.Errorf("%s:%d:%d: %w", f.path, at.Line+1, at.Col+1, err))
			}
		}
	}
	return errors.Join(errs...)
}

// validateSignature returns an error with a suggestion for a signature
// that bennu rejects: a first parameter that is a pointer to the runtime's
// Ctx, or a live template with type parameters, its own or its receiver
// type's.
func validateSignature(sig typecheck.Signature) error {
	if len(sig.Params) == 0 {
		return nil
	}
	first := sig.Params[0]
	if ptr, ok := first.Type.(*types.Pointer); ok && isRuntimeCtx(ptr.Elem()) {
		return fmt.Errorf("the first parameter of the template %s is a pointer to the Ctx (%s); use %s",
			sig.Name, first.Text, strings.TrimPrefix(first.Text, "*"))
	}
	if sig.Generic && isRuntimeCtx(first.Type) {
		// TODO(bilus): Add support for generic state types.
		return fmt.Errorf("the live template %s has type parameters, which bennu does not support; use concrete types", sig.Name)
	}
	return nil
}

// newPackages returns one package per directory of the files, sorted by
// directory, each with its files sorted by path. Every package shares the
// module's index and handlers.
func newPackages(files []TemplFile, index *typecheck.Index, handlers handlers, calls map[*parser.TemplElementExpression]TemplateCall) []*Package {
	byDir := map[string][]TemplFile{}
	for _, f := range files {
		dir := filepath.Dir(f.path)
		byDir[dir] = append(byDir[dir], f)
	}
	var pkgs []*Package
	for _, dir := range slices.Sorted(maps.Keys(byDir)) {
		inDir := byDir[dir]
		slices.SortFunc(inDir, func(a, b TemplFile) int { return strings.Compare(a.path, b.path) })
		pkgs = append(pkgs, &Package{dir: dir, files: inDir, moduleIndex: index, handlers: handlers, calls: calls})
	}
	return pkgs
}
