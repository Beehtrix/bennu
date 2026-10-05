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

// Package is the live templates of one directory's templ files.
type Package struct {
	// Path is the directory the package was loaded from.
	Path string
	list []Template
}

func newPackage(path string, list []Template) Package {
	return Package{Path: path, list: list}
}

// ParseFn parses a templ file at a path, as the caller reads it.
type ParseFn func(path string) (*parser.TemplateFile, error)

// Load reads the directory's live templates through parse, or fails on a broken file.
func Load(dir string, parse ParseFn) (Package, error) {
	paths, err := files(dir)
	if err != nil {
		return Package{}, err
	}
	var list []Template
	for _, path := range paths {
		tf, err := parse(path)
		if err != nil {
			return Package{}, fmt.Errorf("%s: %w", path, err)
		}
		list = append(list, liveTemplates(tf)...)
	}
	return newPackage(dir, list), nil
}

// liveTemplates lists the file's live templates, in position order.
func liveTemplates(tf *parser.TemplateFile) []Template {
	var list []Template
	for _, n := range tf.Nodes {
		node, ok := n.(*parser.HTMLTemplate)
		if !ok {
			continue
		}
		t, err := ParseTemplate(node)
		if err != nil {
			continue
		}
		if _, live := t.Lv(); live {
			list = append(list, t)
		}
	}
	return list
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
func (p Package) Templates() []Template { return slices.Clone(p.list) }

// Lookup returns the package's template with the name, and nothing for a qualified name.
func (p Package) Lookup(name string) (Template, bool) {
	i := slices.IndexFunc(p.list, func(t Template) bool { return t.Name == name })
	if i < 0 {
		return Template{}, false
	}
	return p.list[i], true
}

// FindByStateParam lists the templates whose state parameter has state's type, in order.
func (p Package) FindByStateParam(state gosrc.Param) []Template {
	var list []Template
	for _, t := range p.list {
		if s, err := t.State(); err == nil && s.Type.Name == state.Type.Name {
			list = append(list, t)
		}
	}
	return list
}
