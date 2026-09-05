// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package gosrc parses Go source files to extract information about the types
// and methods.
package gosrc

import (
	"fmt"
	"go/token"
	"go/types"
	"os"
	"strings"

	goast "go/ast"
	goparser "go/parser"
)

// Param is a function/method parameter.
type Param struct{ Name, Type string }

func newParam(name, typ string) Param { return Param{Name: name, Type: typ} }

// TypeName is the parameter's type without a leading pointer.
func (p Param) TypeName() string { return strings.TrimPrefix(p.Type, "*") }

// Signature contains information about a function's signature.
type Signature struct {
	name   string
	Params []Param
}

func newSignature(name string, params []Param) Signature {
	return Signature{name: name, Params: params}
}

// Package contains information about a Go package.
type Package struct {
	types map[string]Type
}

func newPackage() Package { return Package{types: map[string]Type{}} }

// Type reports the named type, and whether the package declares a type
// of that name.
func (p Package) Type(name string) (Type, bool) {
	t, ok := p.types[name]
	return t, ok
}

// Type is a named type with the methods declared on it, by either
// receiver form.
type Type struct {
	name    string
	methods map[string]Signature
}

func newType(name string) Type { return Type{name: name, methods: map[string]Signature{}} }

// Method reports a method's signature, and whether the type declares the
// method.
func (t Type) Method(name string) (Signature, bool) {
	sig, ok := t.methods[name]
	return sig, ok
}

func (t *Type) addMethod(sig Signature) { t.methods[sig.name] = sig }

// Parse extracts information about a Go package from the source files in a
// directory. It skips test files. It ignores build tags, so it may include
// methods from files that are not built. It returns a [Package].
func Parse(dir string) (Package, error) {
	pkgs, err := goparser.ParseDir(token.NewFileSet(), dir, func(fi os.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		return Package{}, fmt.Errorf("gosrc: %w", err)
	}
	found := newPackage()
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				fn, ok := decl.(*goast.FuncDecl)
				if !ok || fn.Recv == nil || len(fn.Recv.List) != 1 {
					continue
				}
				recv := Param{Type: types.ExprString(fn.Recv.List[0].Type)}.TypeName()
				if !token.IsIdentifier(recv) {
					continue
				}
				t, ok := found.types[recv]
				if !ok {
					t = newType(recv)
				}
				t.addMethod(newSignature(fn.Name.Name, paramsOf(fn.Type)))
				found.types[recv] = t
			}
		}
	}
	return found, nil
}

// ParseParams reads a parameter list written as text, "a int, b string",
// the form a signature takes outside a Go file.
func ParseParams(list string) ([]Param, error) {
	parsed, err := goparser.ParseExpr(fmt.Sprintf("func(%s){}", list))
	if err != nil {
		return nil, fmt.Errorf("parameters: %w", err)
	}
	return paramsOf(parsed.(*goast.FuncLit).Type), nil
}

// paramsOf lists a function type's parameters, one entry per name, with
// the type printed the way the source writes it.
func paramsOf(fn *goast.FuncType) []Param {
	var params []Param
	for _, field := range fn.Params.List {
		typ := types.ExprString(field.Type)
		for _, name := range field.Names {
			params = append(params, newParam(name.Name, typ))
		}
	}
	return params
}
