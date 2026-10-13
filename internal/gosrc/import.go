// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc

import (
	"fmt"
	"go/token"
	"strconv"

	goast "go/ast"
	goparser "go/parser"
)

// Import is an import declaration.
type Import struct {
	Path  string
	Alias string
}

// NewImport builds an import with path and alias. The alias names the import.
// An empty alias uses the package's own name.
func NewImport(path, alias string) Import { return Import{Path: path, Alias: alias} }

// Name returns the identifier bound by the import: its alias if present,
// otherwise the package's name.
func (imp Import) Name(x PackageIndex) string {
	if imp.Alias != "" {
		return imp.Alias
	}
	return x.Name(imp.Path)
}

// ParseImports parses the import declarations of a Go source, which needs
// its package clause and nothing past the imports.
func ParseImports(src string) ([]Import, error) {
	f, err := goparser.ParseFile(token.NewFileSet(), "", src, goparser.ImportsOnly)
	if err != nil {
		return nil, fmt.Errorf("imports: %w", err)
	}
	return importsOf(f)
}

// importsOf lists a parsed file's import declarations.
func importsOf(f *goast.File) ([]Import, error) {
	var imports []Import
	for _, spec := range f.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, fmt.Errorf("imports: %w", err)
		}
		alias := ""
		if spec.Name != nil {
			alias = spec.Name.Name
		}
		imports = append(imports, NewImport(path, alias))
	}
	return imports, nil
}
