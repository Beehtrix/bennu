// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc

import (
	"fmt"
	"go/token"
	"maps"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"

	goast "go/ast"
	goparser "go/parser"
)

// Package contains the declarations of a Go package, read from its directory.
type Package struct {
	// Dir is the directory the package was parsed from.
	Dir string
	// Path is the package's import path, or empty outside a module.
	Path  string
	name  string
	types map[string]Type
	index PackageIndex
}

func newPackage(dir, path string, x PackageIndex) Package {
	return Package{Dir: dir, Path: path, types: map[string]Type{}, index: x}
}

// Name returns the name declared in the package clause.
func (p Package) Name() string { return p.name }

// Type looks up the referenced type among this package's declarations.
func (p Package) Type(ref TypeRef) (Type, bool) {
	if ref.Name == "" || ref.Path == "" && ref.Pkg != "" || ref.Path != "" && ref.Path != p.Path {
		return Type{}, false
	}
	t, ok := p.types[ref.Name]
	return t, ok
}

// Types lists the package's types sorted by name.
func (p Package) Types() []Type {
	return slices.SortedFunc(maps.Values(p.types), func(a, b Type) int { return strings.Compare(a.name, b.name) })
}

// TypeAt returns the type at the end of a path of field names from root.
func (p Package) TypeAt(root TypeRef, path ...string) (TypeRef, bool) {
	ref := root
	for _, name := range path {
		typ, ok := p.Type(ref)
		if !ok {
			return TypeRef{}, false
		}
		f, found := typ.field(name)
		if !found {
			return TypeRef{}, false
		}
		ref = f.Type
	}
	return ref, true
}

// Underlying resolves ref through named types to its underlying type.
func (p Package) Underlying(ref TypeRef) (TypeRef, error) {
	seen := map[string]bool{}
	cur := ref
	for cur.Name != "" && !cur.Pointer {
		pkg, err := p.packageOf(cur)
		if err != nil {
			return TypeRef{}, err
		}
		if seen[pkg.Path+"."+cur.Name] {
			return TypeRef{}, fmt.Errorf("gosrc: a cycle of named types at %s", cur.Text)
		}
		seen[pkg.Path+"."+cur.Name] = true
		t, ok := pkg.Type(cur)
		if !ok || t.underlying.Text == "" {
			return cur, nil
		}
		cur = t.underlying
	}
	return cur, nil
}

// packageOf returns the package that declares the reference's names.
func (p Package) packageOf(ref TypeRef) (Package, error) {
	switch {
	case ref.Path == "" && ref.Pkg != "":
		return Package{}, fmt.Errorf("no import declares %s", ref.Pkg)
	case ref.Path == "" || ref.Path == p.Path:
		return p, nil
	}
	return p.index.Package(ref.Path)
}

// DeclaringType returns the type that declares a method of t, through embedded fields.
func (p Package) DeclaringType(t TypeRef, method string) (TypeRef, bool) {
	seen := map[string]bool{}
	level := []TypeRef{t}
	for len(level) > 0 {
		for _, ref := range level {
			seen[ref.Pkg+"."+ref.Name] = true
		}
		var found, next []TypeRef
		fields, unknown := 0, false
		for _, ref := range level {
			typ, ok := p.Type(ref)
			if !ok {
				unknown = true
				continue
			}
			if _, ok := typ.Method(method); ok {
				found = append(found, ref)
			}
			for _, f := range typ.fields {
				if f.Name == method {
					fields++
				}
				if f.embedded && !seen[f.Type.Pkg+"."+f.Type.Name] {
					next = append(next, f.Type)
				}
			}
		}
		switch {
		case len(found) == 1 && fields == 0:
			return found[0], true
		case len(found) > 0 || fields > 0 || unknown:
			return TypeRef{}, false
		}
		level = next
	}
	return TypeRef{}, false
}

// Parse returns the types and methods declared in dir's non-test Go files.
// It uses x, the directory's package index, to find the names of their imports.
// It skips generic types and their methods but does not apply build constraints.
func Parse(dir string, x PackageIndex) (Package, error) {
	pkgs, err := goparser.ParseDir(token.NewFileSet(), dir, func(fi os.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		return Package{}, fmt.Errorf("gosrc: %w", err)
	}
	found := newPackage(dir, x.pathOf(dir), x)
	scopes := map[*goast.File]scope{}
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			imports, err := importsOf(file)
			if err != nil {
				return Package{}, fmt.Errorf("gosrc: %w", err)
			}
			scopes[file] = newScope(imports, x, found.Path)
		}
	}
	if names := slices.Sorted(maps.Keys(pkgs)); len(names) > 0 {
		found.name = names[0] // the first, when the files declare several
	}
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				if gen, ok := decl.(*goast.GenDecl); ok {
					found.addTypes(gen, scopes[file])
					continue
				}
				fn, ok := decl.(*goast.FuncDecl)
				if !ok || fn.Recv == nil || len(fn.Recv.List) != 1 {
					continue
				}
				recv := typeRefOf(fn.Recv.List[0].Type, "")
				if recv.Name == "" {
					continue
				}
				t, ok := found.types[recv.Name]
				if !ok {
					t = newType(recv.Name)
				}
				t.addMethod(newSignature(fn.Name.Name, paramsOf(fn.Type, scopes[file])))
				found.types[recv.Name] = t
			}
		}
	}
	return found, nil
}

// addTypes records the declaration's types, with a struct's fields and an interface's methods.
func (p Package) addTypes(decl *goast.GenDecl, s scope) {
	for _, spec := range decl.Specs {
		ts, ok := spec.(*goast.TypeSpec)
		if !ok || ts.TypeParams != nil {
			continue
		}
		t, ok := p.types[ts.Name.Name]
		if !ok {
			t = newType(ts.Name.Name)
		}
		t.underlying = s.typeRef(ts.Type)
		if it, ok := ts.Type.(*goast.InterfaceType); ok {
			for _, m := range it.Methods.List {
				if ft, ok := m.Type.(*goast.FuncType); ok {
					for _, name := range m.Names {
						t.addMethod(newSignature(name.Name, paramsOf(ft, s)))
					}
				}
			}
		}
		if st, ok := ts.Type.(*goast.StructType); ok {
			for _, field := range st.Fields.List {
				typ := s.typeRef(field.Type)
				tag := ""
				if field.Tag != nil {
					tag, _ = strconv.Unquote(field.Tag.Value) // a literal the parser accepted
				}
				if len(field.Names) == 0 {
					t.addField(newField(typ.Name, typ, true, reflect.StructTag(tag)))
				}
				for _, name := range field.Names {
					t.addField(newField(name.Name, typ, false, reflect.StructTag(tag)))
				}
			}
		}
		p.types[ts.Name.Name] = t
	}
}

// pkgName finds the import name before the dot in a type expression, looking through pointers, slices and arrays.
func pkgName(expr goast.Expr) string {
	for {
		switch e := expr.(type) {
		case *goast.StarExpr:
			expr = e.X
		case *goast.ArrayType:
			expr = e.Elt
		case *goast.SelectorExpr:
			if x, ok := e.X.(*goast.Ident); ok {
				return x.Name
			}
			return ""
		default:
			return ""
		}
	}
}

// importPath returns the path of the import named name.
func importPath(name string, imports []Import, x PackageIndex) string {
	if name == "" {
		return ""
	}
	for _, imp := range imports {
		if imp.Name(x) == name {
			return imp.Path
		}
	}
	return ""
}
