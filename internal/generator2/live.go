package generator2

import (
	"go/format"
	"strings"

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
