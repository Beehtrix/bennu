// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree

// MarshalHTML returns the tree's markup, built in one allocation of its
// length.
func (t *Tree) MarshalHTML() []byte {
	s := newStitcher(make([]byte, 0, t.HTMLLen()))
	s.VisitTree(t)
	return s.b
}

// HTMLLen returns the length of the tree's markup.
func (t *Tree) HTMLLen() int {
	var n htmlLen
	n.VisitTree(t)
	return int(n)
}

// stitcher is the visitor appending a tree's markup, nested trees inline.
type stitcher struct{ b []byte }

func newStitcher(b []byte) *stitcher { return &stitcher{b: b} }

func (s *stitcher) VisitMarkup(m Markup) { s.b = append(s.b, m...) }

func (s *stitcher) VisitTree(t *Tree) {
	for i, static := range t.Statics {
		s.b = append(s.b, static...)
		if i < len(t.Dyns) {
			t.Dyns[i].Accept(s)
		}
	}
}

// VisitList stitches the rows in order, each with the list's statics.
func (s *stitcher) VisitList(l *List) {
	for _, row := range l.Rows {
		s.VisitTree(row)
	}
}

// htmlLen is the visitor counting the bytes of a tree's markup.
type htmlLen int

func (n *htmlLen) VisitMarkup(m Markup) { *n += htmlLen(len(m)) }

func (n *htmlLen) VisitTree(t *Tree) {
	for i, static := range t.Statics {
		*n += htmlLen(len(static))
		if i < len(t.Dyns) {
			t.Dyns[i].Accept(n)
		}
	}
}

// VisitList counts the rows, each with the list's statics.
func (n *htmlLen) VisitList(l *List) {
	for _, row := range l.Rows {
		n.VisitTree(row)
	}
}
