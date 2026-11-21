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
	//`livegen.On(~{ctx.Name()}, ~"method, livegen.Method[func(~{ctx.Type()})](~state.~method))\
}

// emitFieldCtx writes the Ctx of the component at a field of the state.
//
//	lv.WithField("Left")
func emitFieldCtx(ctx, field string) {
	//`~{ctx}.WithField(~"field)\
}

func emitOutsideCapture(format string, args ...any) {
	panic(fmt.Sprintf("rewrite: output outside qudyCapture: "+format, args...))
}
