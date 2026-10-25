//go:build qudy || generate

package sugar2

import (
	"github.com/bilus/bennu/internal/_sugar2/path"
	"github.com/bilus/bennu/internal/_sugar2/scope"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

//go:generate qudy -runtime -o sugar2_qudy_gen.go sugar2_qudy.go

// generateEventHandler writes a method handler as a livegen.On call, such as livegen.On(lv, "Inc", c.Inc).
func generateEventHandler(lv, method string) string {
	key := keyOf(method)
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

// keyOf extracts the method name for use as the handler key, such as Inc from c.Inc.
func keyOf(method string) string {
	sel, err := gosrc.ParseSelector(method)
	if err != nil {
		return method
	}
	return sel.Sel
}

// generateCtxDeclaration writes a context declaration that records its target, as in _lv_1 := lv.WithField("Stats").Target(&b.Stats).
func generateCtxDeclaration(ctx scope.Symbol, own string) string {
	chain := path.Generate(own, ctx.Path)
	return qudyCapture(func() {
		//`~{ctx.Name} := ~{chain}.Target(~{ctx.Target})\
	})
}

// generateFormForField writes a livegen.For call for the form field and its sync, as in livegen.For(lv, &s.Profile, _form.Sync).
func generateFormForField(lv, field string) string {
	return qudyCapture(func() {
		//`~{templsrc.LivegenPkgName}.For(~lv, &~field, ~{formPkgName}.Sync)\
	})
}
