//go:build qudy || generate

package sugar2

import (
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

//go:generate qudy -runtime -o sugar2_qudy_gen.go sugar2_qudy.go

// onCall writes the livegen.On call of a method: livegen.On(lv, "Inc", c.Inc).
func onCall(lv, expr string) string {
	method := methodOf(expr)
	key := keyOf(method)
	return qudyCapture(func() {
		//`~{templsrc.LivegenPkgName}.On(~lv, ~"key, ~method)\
	})
}

// methodOf returns the method a handler names: c.Inc for c.Inc and for c.Inc().
func methodOf(expr string) string {
	if call, err := gosrc.ParseCall(expr); err == nil && len(call.Args) == 0 {
		return call.Fun
	}
	return expr
}

// keyOf returns the method's name, the handler's key: Inc for c.Inc.
func keyOf(method string) string {
	sel, err := gosrc.ParseSelector(method)
	if err != nil {
		return method
	}
	return sel.Sel
}
