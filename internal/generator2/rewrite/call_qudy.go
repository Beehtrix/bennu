//go:build qudy || generate

package rewrite

import (
	"fmt"

	"github.com/bilus/bennu/internal/generator2/info"
)

//go:generate qudy -runtime -emit emitOutsideCapture -o call_qudy_gen.go call_qudy.go

// emitHandlerCall writes the rewritten handler.
//
//	c.Inc
//
// becomes
//
//	livegen.On(lv, "Inc", livegen.Method[func(bennu.Ctx)](c.Inc))
func emitHandlerCall(h info.Handler) {
	ctx, state, method := h.Ctx(), h.Receiver().Name(), h.Method()
	//`livegen.On(~{ctx.Name()}, ~"method, \
	emitHandlerWitness(h)
	//`(~state.~method))\
}

// emitHandlerWitness writes the function that accepts a handler's method,
// so the compiler reports a method of another signature.
//
//	livegen.Method[func(bennu.Ctx)]
func emitHandlerWitness(h info.Handler) {
	//`livegen.Method[func(~{h.Ctx().Type()})]\
}

// emitPathCtx writes the Ctx of the component at the end of a path that
// starts at ctx, one call for each step.
//
//	lv.WithField("Left")
func emitPathCtx(ctx string, path info.Path) error {
	//`~ctx\
	for _, s := range path.Steps() {
		switch s := s.(type) {
		case info.FieldStep:
			//`.WithField(~"{s.Name()})\
		default:
			return fmt.Errorf("internal error: a step of the kind %T has no call of the Ctx", s)
		}
	}
	return nil
}

func emitOutsideCapture(format string, args ...any) {
	panic(fmt.Sprintf("rewrite: output outside qudyCapture: "+format, args...))
}
