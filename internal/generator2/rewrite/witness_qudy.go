//go:build qudy || generate

package rewrite

import "github.com/bilus/bennu/internal/generator2/info"

//go:generate qudy -runtime -emit emitOutsideCapture -o witness_qudy_gen.go witness_qudy.go

// emitHandlerWitness writes the runtime's function for a handler's
// signature around the handler's method, so the compiler reports a method
// of another signature.
//
//	livegen.Method[func(bennu.Ctx)](c.Inc)
func emitHandlerWitness(h info.HandlerAttribute, method string) {
	//`livegen.Method[func(~{h.Ctx().Type()})](~method)\
}

// emitStringCall writes the runtime's call of a value's String method,
// with Stringer constraint.
//
//	livegen.String(s.At)
func emitStringCall(value string) {
	//`livegen.String(~value)\
}
