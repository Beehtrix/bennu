package info

import "github.com/bilus/bennu/internal/generator2/info/internal/typecheck"

// ImportStatement describes an import that a Go or templ file declares.
type ImportStatement struct {
	name string
	path string
}

// ImportReference describes a reference to an import in a Go or templ file.
type ImportReference struct {
	name string
	path string
}

// NewImportStatement returns the import of path. The name is empty for the
// package's own name, an alias, or "." for a dot import.
func NewImportStatement(name, path string) ImportStatement {
	return ImportStatement{name: name, path: path}
}

// Name returns the import's alias, "." for a dot import, or "" for none.
func (i ImportStatement) Name() string {
	return i.name
}

// Path returns the import path.
func (i ImportStatement) Path() string {
	return i.path
}

// Name returns the import's alias, "." for a dot import, or "" for none.
func (r ImportReference) Name() string {
	return r.name
}

// Path returns the import path.
func (r ImportReference) Path() string {
	return r.path
}

// Statement returns the import that a file needs for the reference.
func (r ImportReference) Statement() ImportStatement {
	return ImportStatement(r)
}

func newImportStatement(i typecheck.ImportStatement) ImportStatement {
	return ImportStatement{name: i.Name, path: i.Path}
}

func newImportReference(r typecheck.ImportReference) ImportReference {
	return ImportReference{name: r.Name, path: r.Path}
}
