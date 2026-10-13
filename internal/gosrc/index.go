// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc

import (
	"fmt"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"

	goparser "go/parser"

	"golang.org/x/tools/go/packages"
)

// PackageIndex holds a directory's imported packages by import path, along
// with the directory's own import path.
type PackageIndex struct {
	dir      string              // the directory whose module resolves the paths
	path     string              // the directory's own import path, empty outside a module
	packages map[string]*Package // the types stay nil until a lookup parses them
}

// NewPackageIndex indexes dir's own package and the imports of its .go and
// .templ files with one call to go list.
func NewPackageIndex(dir string) (PackageIndex, error) {
	paths, err := importPaths(dir)
	if err != nil {
		return PackageIndex{}, err
	}
	x := PackageIndex{dir: dir, packages: map[string]*Package{}}
	if err := x.load(append(paths, ".")); err != nil {
		return PackageIndex{}, err
	}
	for path := range x.packages {
		if !slices.Contains(paths, path) {
			x.path = path // the directory's own package, the one pattern that is no import
		}
	}
	return x, nil
}

// load adds the packages at paths with one call to go list in the index's module.
func (x PackageIndex) load(paths []string) error {
	if !inModule(x.dir) {
		return nil
	}
	pkgs, err := packages.Load(&packages.Config{Mode: packages.NeedName | packages.NeedFiles, Dir: x.dir}, paths...)
	if err != nil {
		return fmt.Errorf("gosrc: load package names: %w", err)
	}
	for _, pkg := range pkgs {
		if pkg.Name == "" {
			continue // it failed to load
		}
		found := &Package{name: pkg.Name, Path: pkg.PkgPath}
		if len(pkg.GoFiles) > 0 {
			found.Dir = filepath.Dir(pkg.GoFiles[0])
		}
		x.packages[pkg.PkgPath] = found
	}
	return nil
}

// pathOf returns the import path of the package parsed from dir. It checks
// the index's own directory and its entries, returning an empty string for
// an unknown directory.
func (x PackageIndex) pathOf(dir string) string {
	if filepath.Clean(dir) == filepath.Clean(x.dir) {
		return x.path
	}
	for path, p := range x.packages {
		if p.Dir == dir {
			return path
		}
	}
	return ""
}

// importPaths returns the distinct import paths from dir's non-test .go and
// .templ files.
func importPaths(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("gosrc: %w", err)
	}
	var paths []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || strings.HasSuffix(name, "_test.go") || (filepath.Ext(name) != ".go" && filepath.Ext(name) != ".templ") {
			continue
		}
		file, err := goparser.ParseFile(token.NewFileSet(), filepath.Join(dir, name), nil, goparser.ImportsOnly)
		if err != nil {
			return nil, fmt.Errorf("gosrc: %w", err)
		}
		imports, err := importsOf(file)
		if err != nil {
			return nil, fmt.Errorf("gosrc: %w", err)
		}
		for _, imp := range imports {
			if !slices.Contains(paths, imp.Path) {
				paths = append(paths, imp.Path)
			}
		}
	}
	return paths, nil
}

// inModule checks for go.mod in dir and its parents, starting from dir's
// absolute path. If that path cannot be resolved, it returns true so go list
// can report the problem.
func inModule(dir string) bool {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return true // Let go list report the path error.
	}
	for {
		if _, err := os.Stat(filepath.Join(abs, "go.mod")); err == nil {
			return true
		}
		parent := filepath.Dir(abs)
		if parent == abs {
			return false
		}
		abs = parent
	}
}

// Name returns the package's declared name, falling back to assumedName's
// guess from the import path.
func (x PackageIndex) Name(path string) string {
	if p, ok := x.packages[path]; ok && p.name != "" {
		return p.name
	}
	return assumedName(path)
}

// assumedName derives a name from an import path using goimports' rules.
// It takes the last element, or the preceding one if the last is a major
// version such as v2. It removes a go- prefix, then stops at the first
// character other than a letter, a digit or _. Thus
// github.com/a-h/templ/parser/v2 gives parser, github.com/dustin/go-humanize
// gives humanize, and gopkg.in/yaml.v3 gives yaml.
func assumedName(importPath string) string {
	name := path.Base(importPath)
	if v, ok := strings.CutPrefix(name, "v"); ok {
		if _, err := strconv.Atoi(v); err == nil && path.Dir(importPath) != "." {
			name = path.Base(path.Dir(importPath)) // Skip the major-version suffix.
		}
	}
	name = strings.TrimPrefix(name, "go-")
	if end := strings.IndexFunc(name, func(r rune) bool {
		return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}); end >= 0 {
		name = name[:end]
	}
	return name
}

// Package returns the package at path, loading and parsing it on the first lookup.
func (x PackageIndex) Package(path string) (Package, error) {
	p, ok := x.packages[path]
	if !ok && x.packages != nil {
		if err := x.load([]string{path}); err != nil {
			return Package{}, err
		}
		if p, ok = x.packages[path]; !ok {
			p = &Package{} // a failed load, so a later lookup runs no go list
			x.packages[path], ok = p, true
		}
	}
	if !ok || p.Dir == "" {
		return Package{}, fmt.Errorf("gosrc: no source for %s", path)
	}
	if p.types == nil {
		parsed, err := Parse(p.Dir, x)
		if err != nil {
			return Package{}, err
		}
		*p = parsed
	}
	return *p, nil
}
