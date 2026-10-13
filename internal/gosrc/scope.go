// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc

import goast "go/ast"

// scope resolves the names of a file's type expressions to import paths.
type scope struct {
	imports []Import
	index   PackageIndex
	path    string // the import path of the file's own package
}

func newScope(imports []Import, x PackageIndex, path string) scope {
	return scope{imports: imports, index: x, path: path}
}

// typeRef reads a type expression with its names' package path.
func (s scope) typeRef(expr goast.Expr) TypeRef {
	if name := pkgName(expr); name != "" {
		return typeRefOf(expr, importPath(name, s.imports, s.index))
	}
	return typeRefOf(expr, s.path)
}
