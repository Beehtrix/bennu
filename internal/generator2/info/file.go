package info

import (
	"strings"

	parser "github.com/a-h/templ/parser/v2"
)

// The suffixes of a templ file and of the two Go files generated for it.
const (
	templSuffix     = ".templ"
	templGoSuffix   = "_templ.go"
	componentSuffix = "_live.go"
)

// File is one .templ file.
type File struct {
	path string
	tree *parser.TemplateFile
}

// Path returns the templ file's path.
func (f File) Path() string {
	return f.path
}

// TemplGoPath returns the path of the Go file that templ generates for the
// templ file: X_templ.go beside X.templ.
func (f File) TemplGoPath() string {
	return strings.TrimSuffix(f.path, templSuffix) + templGoSuffix
}

// ComponentPath returns the path of the templ file's component file:
// X_live.go beside X.templ.
func (f File) ComponentPath() string {
	return strings.TrimSuffix(f.path, templSuffix) + componentSuffix
}

// Tree returns templ's tree of the file.
func (f File) Tree() *parser.TemplateFile {
	return f.tree
}
