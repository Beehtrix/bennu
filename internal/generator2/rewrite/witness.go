package rewrite

import (
	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info"
	"github.com/bilus/bennu/internal/gosrc"
)

// witnessedHandler returns a handler's method inside the witness of its
// signature.
//
//	c.Inc    livegen.Method[func(bennu.Ctx)](/*line page.templ:6:23*/c.Inc/*line page_templ.go:41:95*/)
func witnessedHandler(h info.HandlerAttribute, method parser.Expression, templPath string) string {
	pinned := marked(method, templPath)
	return qudyCapture(func() { emitHandlerWitness(h, pinned) })
}

// stringCall returns a value inside the runtime's call of its String method.
//
//	s.At    livegen.String(s.At)
func stringCall(value string) string {
	return qudyCapture(func() { emitStringCall(value) })
}

// marked returns an expression's text between two line markers, so the
// compiler reports a mistake inside it at its place in the templ file.
//
//	c.Count    /*line page.templ:6:8*/c.Count/*line page_templ.go:41:60*/
func marked(e parser.Expression, templPath string) string {
	from := e.Range.From
	return gosrc.Marked(e.Value, templPath, int(from.Line)+1, int(from.Col)+1)
}
