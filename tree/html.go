// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree

import "strings"

func (t *Tree) MarshalHTML() []byte {
	var b strings.Builder
	newStitcher(&b).VisitTree(t)
	return []byte(b.String())
}

// stitcher is the visitor writing a tree's markup, nested trees inline.
type stitcher struct{ b *strings.Builder }

func newStitcher(b *strings.Builder) stitcher { return stitcher{b: b} }

func (s stitcher) VisitMarkup(m Markup) { s.b.WriteString(string(m)) }

func (s stitcher) VisitTree(t *Tree) {
	for i, static := range t.Statics {
		s.b.WriteString(static)
		if i < len(t.Dyns) {
			t.Dyns[i].Accept(s)
		}
	}
}

// VisitList stitches the rows in order, each with the list's statics.
func (s stitcher) VisitList(l *List) {
	for _, row := range l.Rows {
		s.VisitTree(row)
	}
}
