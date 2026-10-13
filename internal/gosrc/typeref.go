// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc

import (
	"fmt"
	"go/types"
	"reflect"

	goast "go/ast"
	goparser "go/parser"
)

// TypeRef is a type expression as written, before resolution.
type TypeRef struct {
	Text    string
	Pointer bool
	Pkg     string
	Name    string
	Path    string // the import path of the package that declares the names, or empty
}

// ParseType parses a type expression, "*pkg.T".
func ParseType(text string) (TypeRef, error) {
	parsed, err := goparser.ParseExpr(text)
	if err != nil {
		return TypeRef{}, fmt.Errorf("%s: %w", text, err)
	}
	return typeRefOf(parsed, ""), nil
}

func typeRefOf(expr goast.Expr, path string) TypeRef {
	ref := TypeRef{Text: types.ExprString(expr), Path: path}
	if star, ok := expr.(*goast.StarExpr); ok {
		ref.Pointer = true
		expr = star.X
	}
	switch e := expr.(type) {
	case *goast.Ident:
		ref.Name = e.Name
	case *goast.SelectorExpr:
		if x, ok := e.X.(*goast.Ident); ok {
			ref.Pkg, ref.Name = x.Name, e.Sel.Name
		}
	}
	return ref
}

// Kind returns the kind the text shows, and Invalid for a named type.
func (ref TypeRef) Kind() reflect.Kind {
	parsed, err := goparser.ParseExpr(ref.Text)
	if err != nil {
		return reflect.Invalid
	}
	switch e := goast.Unparen(parsed).(type) {
	case *goast.StarExpr:
		return reflect.Pointer
	case *goast.ArrayType:
		if e.Len == nil {
			return reflect.Slice
		}
		return reflect.Array
	case *goast.MapType:
		return reflect.Map
	case *goast.ChanType:
		return reflect.Chan
	case *goast.FuncType:
		return reflect.Func
	case *goast.StructType:
		return reflect.Struct
	case *goast.InterfaceType:
		return reflect.Interface
	case *goast.Ident:
		return predeclared[e.Name]
	}
	return reflect.Invalid
}

// predeclared is the kind of each predeclared type, by name.
var predeclared = map[string]reflect.Kind{
	"bool": reflect.Bool, "string": reflect.String,
	"int": reflect.Int, "int8": reflect.Int8, "int16": reflect.Int16, "int32": reflect.Int32, "int64": reflect.Int64,
	"uint": reflect.Uint, "uint8": reflect.Uint8, "uint16": reflect.Uint16, "uint32": reflect.Uint32, "uint64": reflect.Uint64,
	"uintptr": reflect.Uintptr, "float32": reflect.Float32, "float64": reflect.Float64,
	"complex64": reflect.Complex64, "complex128": reflect.Complex128,
	"byte": reflect.Uint8, "rune": reflect.Int32,
	"error": reflect.Interface, "any": reflect.Interface, "comparable": reflect.Interface,
}

// Elem returns the element type written in a pointer, slice, array, map or channel type.
func (ref TypeRef) Elem() (TypeRef, bool) {
	parsed, err := goparser.ParseExpr(ref.Text)
	if err != nil {
		return TypeRef{}, false
	}
	var elt goast.Expr
	switch e := goast.Unparen(parsed).(type) {
	case *goast.StarExpr:
		elt = e.X
	case *goast.ArrayType:
		elt = e.Elt
	case *goast.MapType:
		elt = e.Value
	case *goast.ChanType:
		elt = e.Value
	default:
		return TypeRef{}, false
	}
	return typeRefOf(elt, ref.Path), true
}
