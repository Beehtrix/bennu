package info

import (
	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
	xslices "github.com/bilus/bennu/pkg/slices"
)

// TemplFile is one .templ file.
type TemplFile struct {
	file typecheck.TemplFile
}

// Path returns the templ file's path.
func (f TemplFile) Path() string {
	return f.file.Path
}

// TemplGoPath returns the path of the Go file that templ generates for the
// templ file: X_templ.go beside X.templ.
func (f TemplFile) TemplGoPath() string {
	return f.file.TemplGoPath()
}

// ComponentPath returns the path of the templ file's component file:
// X_live.go beside X.templ.
func (f TemplFile) ComponentPath() string {
	return f.file.ComponentPath()
}

// Tree returns templ's tree of the file.
func (f TemplFile) Tree() *parser.TemplateFile {
	return f.file.Tree
}

// Imports returns the imports that the templ file declares, in its order.
func (f TemplFile) Imports() []ImportStatement {
	return xslices.Map(f.file.Imports(), newImportStatement)
}
