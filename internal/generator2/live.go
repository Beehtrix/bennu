package generator2

import (
	"cmp"
	"go/format"
	"maps"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info"
)

// livegenImport is the import of the runtime's package for generated code.
var livegenImport = info.NewImport("", "github.com/bilus/bennu/livegen")

// liveFile returns the Go source with a tree function for each live
// template of the file, or nil for a file without one.
func liveFile(p *info.Package, f info.File) ([]byte, error) {
	w := &codeEmitter{}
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
		w.emitTreeFunc(t, markup)
		live = true
	}
	if !live {
		return nil, nil
	}
	return format.Source(w.source(f.Tree().Package.Expression.Value))
}

// useImport records imports that the emitted code names.
func (w *codeEmitter) useImport(imports ...info.Import) {
	if w.imports == nil {
		w.imports = map[info.Import]bool{}
	}
	for _, i := range imports {
		w.imports[i] = true
	}
}

// source returns the whole file: the head with the recorded imports,
// sorted by path and name, then the tree functions.
func (w *codeEmitter) source(packageClause string) []byte {
	imports := slices.Collect(maps.Keys(w.imports))
	slices.SortFunc(imports, func(a, b info.Import) int {
		return cmp.Or(cmp.Compare(a.Path(), b.Path()), cmp.Compare(a.Name(), b.Name()))
	})
	head := qudyCapture(func() { w.emitHeader(packageClause, imports) })
	return append([]byte(head), w.out.Bytes()...)
}

// withoutWhitespace drops the whitespace nodes. templ renders none of
// them; a node's own trailing space decides the space after it.
func withoutWhitespace(nodes []parser.Node) []parser.Node {
	var out []parser.Node
	for _, n := range nodes {
		if _, ok := n.(*parser.Whitespace); !ok {
			out = append(out, n)
		}
	}
	return out
}

// needsSpaceBetween reports whether templ renders a space between two
// neighbors: both are inline, and the source has white space after the
// first.
//
//	<b>a</b> <i>b</i>    a space
//	<p>a</p> <p>b</p>    no space, p is a block element
func needsSpaceBetween(n, next parser.Node) bool {
	trailer, ok := n.(parser.WhitespaceTrailer)
	return ok && trailer.Trailing() != parser.SpaceNone && isInline(n) && isInline(next)
}

// isInline reports whether the node is text or an inline element.
func isInline(n parser.Node) bool {
	switch n := n.(type) {
	case *parser.Text:
		return true
	case *parser.Element:
		return !n.IsBlockElement()
	}
	return false
}

// constantValue returns a constant attribute's value as templ renders it:
// a class attribute's names with one space between them.
func constantValue(a *parser.ConstantAttribute) string {
	if strings.EqualFold(a.Key.String(), "class") {
		return strings.Join(strings.Fields(a.Value), " ")
	}
	return a.Value
}
