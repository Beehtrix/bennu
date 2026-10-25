//go:build qudy || generate

package sugar2

import (
	"github.com/bilus/bennu/internal/_sugar2/path"
	"github.com/bilus/bennu/internal/_sugar2/scope"
)

//go:generate qudy -runtime -o sugar2_qudy_gen.go sugar2_qudy.go

// generateCtxDeclaration writes a context declaration that records its target, as in _lv_1 := lv.WithField("Stats").Target(&b.Stats).
func generateCtxDeclaration(ctx scope.Symbol, own string) string {
	chain := path.Generate(own, ctx.Path)
	return qudyCapture(func() {
		//`~{ctx.Name} := ~{chain}.Target(~{ctx.Target})\
	})
}
