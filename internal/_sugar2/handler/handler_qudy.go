//go:build qudy || generate

package handler

import "github.com/bilus/bennu/internal/templsrc"

//go:generate qudy -runtime -o handler_qudy_gen.go handler_qudy.go

// generateEventHandler writes a method handler as a livegen.On call, such as livegen.On(lv, "Inc", c.Inc).
func generateEventHandler(lv, key, method string) string {
	return qudyCapture(func() {
		//`~{templsrc.LivegenPkgName}.On(~lv, ~"key, ~method)\
	})
}

// generateValueAttrName writes an attribute name for sending a parameter value, such as phx-value-n.
func generateValueAttrName(name string) string {
	return qudyCapture(func() {
		//`phx-value-~name\
	})
}
