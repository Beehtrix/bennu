package info

import "github.com/bilus/bennu/internal/generator2/info/internal/typecheck"

// Import is one import of a Go file.
type Import struct {
	name string
	path string
}

// NewImport returns the import of path. The name is empty for the
// package's own name, an alias, or "." for a dot import.
func NewImport(name, path string) Import {
	return Import{name: name, path: path}
}

func newImport(i typecheck.Import) Import {
	return NewImport(i.Name, i.Path)
}

// Name returns the import's alias, "." for a dot import, or "" for none.
func (i Import) Name() string {
	return i.name
}

// Path returns the import path.
func (i Import) Path() string {
	return i.path
}
