// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc

import (
	"fmt"

	goast "go/ast"
	goparser "go/parser"
)

// Param is a function/method parameter.
type Param struct {
	Name string
	Type TypeRef
}

func newParam(name string, typ TypeRef) Param { return Param{Name: name, Type: typ} }

// String is the parameter as a signature writes it: the name, a space and
// the type, or the type alone when the parameter has no name.
func (p Param) String() string {
	if p.Name == "" {
		return p.Type.Text
	}
	return fmt.Sprintf("%s %s", p.Name, p.Type.Text)
}

// Signature contains information about a function's signature.
type Signature struct {
	name   string
	Params []Param
}

func newSignature(name string, params []Param) Signature {
	return Signature{name: name, Params: params}
}

// ParseParams reads a parameter list written as text, "a int, b string",
// the form a signature takes outside a Go file.
func ParseParams(list string) ([]Param, error) {
	parsed, err := goparser.ParseExpr(fmt.Sprintf("func(%s){}", list))
	if err != nil {
		return nil, fmt.Errorf("parameters: %w", err)
	}
	return paramsOf(parsed.(*goast.FuncLit).Type, newScope(nil, PackageIndex{}, "")), nil
}

// paramsOf lists a function type's parameters, one entry per name, or one
// per field without a name, with the type printed the way the source writes
// it. An unnamed parameter keeps an empty name, so a handler declared as
// Inc(bennu.Ctx) still leads with Ctx for the generator.
func paramsOf(fn *goast.FuncType, s scope) []Param {
	var params []Param
	for _, field := range fn.Params.List {
		typ := s.typeRef(field.Type)
		if len(field.Names) == 0 {
			params = append(params, newParam("", typ))
		}
		for _, name := range field.Names {
			params = append(params, newParam(name.Name, typ))
		}
	}
	return params
}
