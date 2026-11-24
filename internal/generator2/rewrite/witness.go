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
func witnessedHandler(h info.Handler, method parser.Expression, templPath string) (string, error) {
	from := method.Range.From
	pinned, err := gosrc.Marked(method.Value, templPath, int(from.Line)+1, int(from.Col)+1)
	if err != nil {
		return "", err
	}
	return qudyCapture(func() { emitHandlerWitness(h, pinned) }), nil
}

// stringCall returns a value inside the runtime's call of its String method.
//
//	s.At    livegen.String(/*line page.templ:6:8*/s.At/*line page_templ.go:41:60*/)
func stringCall(value parser.Expression, templPath string) (string, error) {
	from := value.Range.From
	pinned, err := gosrc.Marked(value.Value, templPath, int(from.Line)+1, int(from.Col)+1)
	if err != nil {
		return "", err
	}
	return qudyCapture(func() { emitStringCall(pinned) }), nil
}
