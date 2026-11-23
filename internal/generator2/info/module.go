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
	"github.com/bilus/bennu/internal/generator2/internal/generr"
)

// Module holds the packages under a single directory, typically a project root.
type Module struct {
	pkgs []*Package
}

// Load recursively parses and type checks .templ and .go files in a directory.
func Load(dir string) (*Module, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	files, err := parseFiles(dir)
	if err != nil {
		return nil, err
	}
	decls, err := parseDeclarations(files)
	if err != nil {
		return nil, err
	}
	if err := validateTemplDecls(files, decls); err != nil {
		return nil, err
	}
	defs, err := parseDefinitions(decls)
	if err != nil {
		return nil, err
	}
	return &Module{pkgs: newPackages(files, decls, defs, collectHandlers(files, decls, defs), collectTemplateCalls(files, decls))}, nil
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
			return generr.WrapTemplateError(path, err)
		}
		files = append(files, TemplFile{path: path, tree: tree})
		return nil
	})
	return files, err
}

// parseDeclarations type checks the declarations of the templ files, and
// returns them or their compile errors as one error.
func parseDeclarations(files []TemplFile) (*typecheck.Declarations, error) {
	sources := make([]typecheck.Source, len(files))
	for i, f := range files {
		sources[i] = typecheck.Source{Path: f.path, Tree: f.tree, TemplGoPath: f.TemplGoPath(), ComponentPath: f.ComponentPath()}
		if hasEventAttribute(f) {
			// The witness of a handler names the runtime's package for
			// generated code.
			sources[i].CheckImports = []string{livegenPath}
		}
	}
	decls, err := typecheck.ParseDeclarations(sources)
	if err != nil {
		return nil, err
	}
	if err := decls.Err(); err != nil {
		return nil, err
	}
	return decls, nil
}

// parseDefinitions type checks the templates' bodies, and returns them or
// their compile errors as one error.
func parseDefinitions(decls *typecheck.Declarations) (*typecheck.Definitions, error) {
	defs, err := decls.ParseDefinitions()
	if err != nil {
		return nil, err
	}
	if err := defs.Err(); err != nil {
		return nil, err
	}
	return defs, nil
}

// validateTemplDecls verifies that every template's declaration is supported by bennu.
func validateTemplDecls(files []TemplFile, decls *typecheck.Declarations) error {
	var errs []error
	for _, f := range files {
		for _, n := range f.tree.Nodes {
			t, ok := n.(*parser.HTMLTemplate)
			if !ok {
				continue
			}
			checked, ok := decls.LookupFunctionDecl(t)
			if !ok {
				continue
			}
			decl, ok := newTemplDecl(checked)
			if !ok {
				continue
			}
			if err := validateTemplDecl(decl); err != nil {
				errs = append(errs, generr.WrapTemplateError(f.path, generr.NewSyntaxError(t.Expression.Range.From, "%w", err)))
			}
		}
	}
	return errors.Join(errs...)
}

// validateTemplDecl verifies that a template's declaration is supported by bennu.
func validateTemplDecl(decl FunctionDecl[Templ]) error {
	if len(decl.params) == 0 {
		return nil
	}
	first := decl.params[0].Type()
	if elem, ok := first.Elem(); ok && elem.IsRuntimeCtx() {
		return fmt.Errorf("the first parameter of the template %s is a pointer to the Ctx (%s); use %s", decl.Name(), first, elem)
	}
	if decl.IsGeneric() && first.IsRuntimeCtx() {
		// TODO(bilus): Add support for generic state types.
		return fmt.Errorf("the live template %s has type parameters, which bennu does not support; use concrete types", decl.Name())
	}
	return nil
}

func newPackages(files []TemplFile, decls *typecheck.Declarations, defs *typecheck.Definitions, handlers handlers, calls map[*parser.TemplElementExpression]TemplateCall) []*Package {
	byDir := map[string][]TemplFile{}
	for _, f := range files {
		dir := filepath.Dir(f.path)
		byDir[dir] = append(byDir[dir], f)
	}
	var pkgs []*Package
	for _, dir := range slices.Sorted(maps.Keys(byDir)) {
		inDir := byDir[dir]
		slices.SortFunc(inDir, func(a, b TemplFile) int { return strings.Compare(a.path, b.path) })
		pkgs = append(pkgs, &Package{dir: dir, files: inDir, decls: decls, defs: defs, handlers: handlers, calls: calls})
	}
	return pkgs
}

// hasEventAttribute reports whether a template of the file has an
// attribute for an event with an expression.
func hasEventAttribute(f TemplFile) bool {
	for _, n := range f.tree.Nodes {
		if t, ok := n.(*parser.HTMLTemplate); ok && len(eventAttributes(t.Children)) > 0 {
			return true
		}
	}
	return false
}
