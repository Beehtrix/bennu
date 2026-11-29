package info

import (
	"strings"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
	xslices "github.com/bilus/bennu/pkg/slices"
)

// The suffixes of a templ file and of the two Go files generated for it.
const (
	templSuffix     = ".templ"
	templGoSuffix   = "_templ.go"
	componentSuffix = "_live.go"
)

// TemplFile is one .templ file.
type TemplFile struct {
	path string
	tree *parser.TemplateFile
}

// Path returns the templ file's path.
func (f TemplFile) Path() string {
	return f.path
}

// TemplGoPath returns the path of the Go file that templ generates for the
// templ file: X_templ.go beside X.templ.
func (f TemplFile) TemplGoPath() string {
	return strings.TrimSuffix(f.path, templSuffix) + templGoSuffix
}

// ComponentPath returns the path of the templ file's component file:
// X_live.go beside X.templ.
func (f TemplFile) ComponentPath() string {
	return strings.TrimSuffix(f.path, templSuffix) + componentSuffix
}

// Tree returns templ's tree of the file.
func (f TemplFile) Tree() *parser.TemplateFile {
	return f.tree
}

// Imports returns the imports that the templ file declares, in its order.
func (f TemplFile) Imports() []ImportStatement {
	return xslices.Map(typecheck.Source{Path: f.path, Tree: f.tree, TemplGoPath: "", ComponentPath: ""}.Imports(), newImportStatement)
}
