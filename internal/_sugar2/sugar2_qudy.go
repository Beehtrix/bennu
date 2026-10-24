//go:build qudy || generate

package sugar2

import (
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

//go:generate qudy -runtime -o sugar2_qudy_gen.go sugar2_qudy.go

// onCall writes a livegen.On call for a method, such as livegen.On(lv, "Inc", c.Inc).
func onCall(lv, method string) string {
	key := keyOf(method)
	return qudyCapture(func() {
		//`~{templsrc.LivegenPkgName}.On(~lv, ~"key, ~method)\
	})
}

// valueKey writes the name of an attribute that sends a parameter value, such as phx-value-n.
func valueKey(name string) string {
	return qudyCapture(func() {
		//`phx-value-~name\
	})
}

// keyOf returns the method name used as the handler key, such as Inc for c.Inc.
func keyOf(method string) string {
	sel, err := gosrc.ParseSelector(method)
	if err != nil {
		return method
	}
	return sel.Sel
}

// withSteps writes a ctx followed by a With call for each step of a path: lv.WithField("Stats").
func withSteps(ctx string, steps []pathStep) string {
	return qudyCapture(func() {
		//`~ctx\
		for _, s := range steps {
			switch s.kind {
			case keyStep:
				//`.WithKey(~{s.name})\
			case methodStep:
				//`.WithCall(~"s.name)\
			default:
				//`.WithField(~"s.name)\
			}
		}
	})
}

// contextDeclaration writes the code that declares a context and records its target: _lv_1 := lv.WithField("Stats").Target(&b.Stats).
func contextDeclaration(ctx symbol, own string) string {
	chain := withSteps(own, ctx.path)
	return qudyCapture(func() {
		//`~{ctx.name} := ~{chain}.Target(~{ctx.target})\
	})
}
