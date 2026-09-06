// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"
	"strings"

	"github.com/bilus/live-templ/gosrc"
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
	call, err := gosrc.ParseCall(expr)
	if err != nil || !strings.HasSuffix(call.Fun, ".On") || len(call.Args) != 1 {
		return handlerRef{}, fmt.Errorf("%s: want a live.On call", expr)
	}
	sel, err := gosrc.ParseSelector(call.Args[0])
	if err != nil || len(sel.Path) != 1 {
		return handlerRef{}, fmt.Errorf("%s: want a method of the template's state", expr)
	}
	return handlerRef{receiver: sel.Path[0], method: sel.Sel}, nil
}
