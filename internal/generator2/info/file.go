package info

import parser "github.com/a-h/templ/parser/v2"

// File is one .templ file.
type File struct {
	path string
	tree *parser.TemplateFile
}

// Path returns the templ file's path.
func (f File) Path() string {
	return f.path
}

// Tree returns templ's tree of the file.
func (f File) Tree() *parser.TemplateFile {
	return f.tree
}
