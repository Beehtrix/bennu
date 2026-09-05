// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"
	goast "go/ast"
	goparser "go/parser"
)

// sourceElement is an element with live.On calls, the element the browser
// events come from.
type sourceElement struct {
	name    string
	values  map[string]string
	targets []handlerRef
}

// handlerRef is a live.On call's argument taken apart: the receiver it
// is called on, and the method it names.
type handlerRef struct{ receiver, method string }

// handlerRefOf reads the handler out of a live.On call. The whole
// attribute value has to be the call, so a live.On buried in a larger
// expression is an error, and the argument has to be a method of one of
// the template's parameters, named directly.
func handlerRefOf(expr string) (handlerRef, error) {
	parsed, err := goparser.ParseExpr(expr)
	if err != nil {
		return handlerRef{}, fmt.Errorf("%s: %w", expr, err)
	}
	call, ok := parsed.(*goast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return handlerRef{}, fmt.Errorf("%s: want a live.On call", expr)
	}
	fn, ok := call.Fun.(*goast.SelectorExpr)
	if !ok || fn.Sel.Name != "On" {
		return handlerRef{}, fmt.Errorf("%s: want a live.On call", expr)
	}
	handler, ok := call.Args[0].(*goast.SelectorExpr)
	if !ok {
		return handlerRef{}, fmt.Errorf("%s: want a method of the template's state", expr)
	}
	receiver, ok := handler.X.(*goast.Ident)
	if !ok {
		return handlerRef{}, fmt.Errorf("%s: want a method of the template's state", expr)
	}
	return handlerRef{receiver: receiver.Name, method: handler.Sel.Name}, nil
}
