//go:build qudy || generate

package sugar2

import (
	"github.com/bilus/bennu/internal/_sugar2/path"
	"github.com/bilus/bennu/internal/_sugar2/scope"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

//go:generate qudy -runtime -o sugar2_qudy_gen.go sugar2_qudy.go

// generateEventHandler writes a livegen.On call for a method, such as livegen.On(lv, "Inc", c.Inc).
func generateEventHandler(lv, method string) string {
	key := keyOf(method)
	return qudyCapture(func() {
		//`~{templsrc.LivegenPkgName}.On(~lv, ~"key, ~method)\
	})
}

// generateValueAttrName writes the name of an attribute that sends a parameter value, such as phx-value-n.
func generateValueAttrName(name string) string {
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

// generateCtxDeclaration writes the code that declares a context and records its target: _lv_1 := lv.WithField("Stats").Target(&b.Stats).
func generateCtxDeclaration(ctx scope.Symbol, own string) string {
	chain := path.Chain(own, ctx.Path)
	return qudyCapture(func() {
		//`~{ctx.Name} := ~{chain}.Target(~{ctx.Target})\
	})
}

// generateFormForField writes the livegen.For call of a form's field, with the form's sync: livegen.For(lv, &s.Profile, _form.Sync).
func generateFormForField(lv, field string) string {
	return qudyCapture(func() {
		//`~{templsrc.LivegenPkgName}.For(~lv, &~field, ~{formPkgName}.Sync)\
	})
}
