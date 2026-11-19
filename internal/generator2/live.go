package generator2

import (
	"go/format"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info"
)

// liveFile returns the Go source with a tree function for each live
// template of the file, or nil for a file without one.
func liveFile(p *info.Package, f info.File) ([]byte, error) {
	w := &codeEmitter{}
	w.emitHeader(f.Tree().Package.Expression.Value)
	live := false
	for _, n := range f.Tree().Nodes {
		node, ok := n.(*parser.HTMLTemplate)
		if !ok {
			continue
		}
		t, ok := p.Template(node)
		if !ok || !t.IsLive() {
			continue
		}
		var err error
		markup := qudyCapture(func() { err = w.emitMarkup(node.Children) })
		if err != nil {
			return nil, err
		}
		w.emitTreeFunc(t.Name(), t.Params(), markup)
		live = true
	}
	if !live {
		return nil, nil
	}
	return format.Source(w.out.Bytes())
}
