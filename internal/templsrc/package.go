// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package templsrc

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/gosrc"
)

// Package is the templ files of one directory, as a rewrite leaves them.
type Package struct {
	// Path is the directory the package was loaded from.
	Path  string
	files []File
}

func newPackage(path string, files []File) Package {
	return Package{Path: path, files: files}
}

// File is a templ file of a package, with its live templates.
type File struct {
	Path      string
	Tree      *parser.TemplateFile // the tree as the rewrite leaves it
	Templates []Template           // the live templates, in position order
}

func newFile(path string, tree *parser.TemplateFile, templates []Template) File {
	return File{Path: path, Tree: tree, Templates: templates}
}

// RewriteFn rewrites a parsed templ file in place.
type RewriteFn func(tf *parser.TemplateFile) error

// Load parses the directory's templ files, and applies rewriteFn to each unless it is nil.
// It fails on a file that does not parse, and names the file.
func Load(dir string, rewriteFn RewriteFn) (Package, error) {
	paths, err := files(dir)
	if err != nil {
		return Package{}, err
	}
	var list []File
	for _, path := range paths {
		f, err := loadFile(path, rewriteFn)
		if err != nil {
			return Package{}, fmt.Errorf("%s: %w", path, err)
		}
		list = append(list, f)
	}
	return newPackage(dir, list), nil
}

// loadFile parses a templ file, rewrites it, and reads its live templates.
func loadFile(path string, rewriteFn RewriteFn) (File, error) {
	tree, err := parser.Parse(path)
	if err != nil {
		return File{}, err
	}
	if rewriteFn != nil {
		if err := rewriteFn(tree); err != nil {
			return File{}, err
		}
	}
	templates, err := liveTemplates(tree)
	if err != nil {
		return File{}, err
	}
	return newFile(path, tree, templates), nil
}

// liveTemplates lists the file's live templates in position order, or fails on a signature.
func liveTemplates(tf *parser.TemplateFile) ([]Template, error) {
	imports, err := Imports(tf)
	if err != nil {
		return nil, err
	}
	var list []Template
	for _, n := range tf.Nodes {
		node, ok := n.(*parser.HTMLTemplate)
		if !ok {
			continue
		}
		t, err := ParseTemplate(node, imports)
		if err != nil {
			return nil, err
		}
		if _, live := t.Lv(); live {
			list = append(list, t)
		}
	}
	return list, nil
}

// Imports returns the imports of the file's Go blocks.
func Imports(tf *parser.TemplateFile) ([]gosrc.Import, error) {
	var imports []gosrc.Import
	for _, n := range tf.Nodes {
		g, ok := n.(*parser.TemplateFileGoExpression)
		if !ok {
			continue
		}
		found, err := gosrc.ParseImports("package p\n" + g.Expression.Value)
		if err != nil {
			return nil, err
		}
		imports = append(imports, found...)
	}
	return imports, nil
}

// files lists the .templ files of a directory, in name order.
func files(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".templ") {
			paths = append(paths, filepath.Join(dir, entry.Name()))
		}
	}
	return paths, nil
}

// Templates returns the package's live templates ordered by file and source position.
func (p Package) Templates() []Template {
	var list []Template
	for _, f := range p.files {
		list = append(list, f.Templates...)
	}
	return list
}

// Files returns the package's templ files, in name order.
func (p Package) Files() []File { return slices.Clone(p.files) }

// File returns the package's templ file at the path, as Load joined it.
func (p Package) File(path string) (File, bool) {
	i := slices.IndexFunc(p.files, func(f File) bool { return f.Path == path })
	if i < 0 {
		return File{}, false
	}
	return p.files[i], true
}

// Lookup returns the package's template with the name, and nothing for a qualified name.
func (p Package) Lookup(name string) (Template, bool) {
	list := p.Templates()
	i := slices.IndexFunc(list, func(t Template) bool { return t.Name == name })
	if i < 0 {
		return Template{}, false
	}
	return list[i], true
}

// StateGroups lists the live templates on each state type, the types in the order of their first templates.
func (p Package) StateGroups() [][]Template {
	var groups [][]Template
	for _, t := range p.Templates() {
		name := t.StateTypeName()
		if name == "" {
			continue
		}
		i := slices.IndexFunc(groups, func(g []Template) bool { return g[0].StateTypeName() == name })
		if i < 0 {
			groups = append(groups, []Template{t})
			continue
		}
		groups[i] = append(groups[i], t)
	}
	return groups
}
