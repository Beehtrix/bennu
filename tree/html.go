// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree

// MarshalHTML builds the tree's markup in one allocation sized to its
// exact byte length.
func (t *Tree) MarshalHTML() []byte {
	s := newStitcher(make([]byte, 0, t.HTMLLen()))
	s.VisitTree(t)
	return s.b
}

// HTMLLen returns the byte length of the tree's markup.
func (t *Tree) HTMLLen() int {
	var n htmlLen
	n.VisitTree(t)
	return int(n)
}

// stitcher appends markup in document order, including nested trees.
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

// VisitList appends each row's markup in order, repeating the list's statics.
func (s *stitcher) VisitList(l *List) {
	for _, row := range l.Rows {
		s.VisitTree(row)
	}
}

// htmlLen counts markup bytes using the same traversal as stitcher.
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

// VisitList counts markup bytes for every row, including its statics.
func (n *htmlLen) VisitList(l *List) {
	for _, row := range l.Rows {
		n.VisitTree(row)
	}
}
