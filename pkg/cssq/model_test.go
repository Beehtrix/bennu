package cssq_test

import (
	"html"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/bilus/bennu/pkg/cssq"
)

// TestDocument_Select_AgreesWithModel checks cssq against a model of a
// document: a tree of elements, texts and comments.
//
// It is a stateful rapid test. t.Repeat runs a random sequence of the
// actions in its map, and runs the action named "", the check, before and
// after each of them. On a failure rapid shrinks the sequence and prints
// the failing HTML. It saves the case under testdata/rapid and replays it
// on the next run.
//
// Four actions grow the tree. "element", "text" and "comment" insert a new
// node at a random place, and "wrap" puts an existing node inside a new
// element, which nests elements deeper. An element draws its tag, id,
// classes and data-v value from small alphabets, so that tags and classes
// recur across elements. It also draws a look: the quotes, the spaces, the
// case of its tags, the order of its attributes and the form of a void
// element (<br>, <br/> or <br />).
//
// The check renders the tree as HTML and records the outer and the inner
// range of each element. Here is a tree after seven actions, in the
// plainest look:
//
//	div#a.x
//	  p.x.y
//	    "t"
//	    br
//	  comment "c"
//	span
//	  "1 > 0"
//
//	<div id="a" class="x"><p class="x y">t<br></p><!--c--></div><span>1 > 0</span>
//
//	        outer   inner
//	div      0:60   22:54
//	p       22:46   37:42
//	br      38:42   42:42
//	span    60:78   66:71
//
// cssq must parse the HTML. The check then compares three things with the
// model, by the elements' outer ranges:
//
//   - All elements. When the check selects each tag of the alphabet, the
//     results together must hold exactly the model's elements, each with
//     the model's tag, attributes, inner range and inner HTML.
//   - A path. The check picks a target, here the br, and builds a selector
//     from the target and some of its ancestors, each by some of its own
//     tag, id and classes: "#a .y > br". The selector has > only between
//     an element and its parent, so the target must be among the results.
//   - A random selector, such as "div > .x" or "span#c". Its alphabets also
//     hold a tag, an id and a class of no element (em, c, w).
//
// drawText writes both selectors with random spaces, a random case of tags
// and a random order of ids and classes.
//
// For the path and the random selector, the model's own matcher gives the
// expected results: selector.matches applies CSS's descendant and child
// rules to the tree, not to the HTML. Here "#a .y > br" selects the br
// (38:42), "div > .x" the p (22:46), and "span#c" nothing. cssq must
// return the same outer ranges, in document order.
func TestDocument_Select_AgreesWithModel(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		m := new(model)
		t.Repeat(map[string]func(*rapid.T){
			"element": m.addElement,
			"text":    m.addText,
			"comment": m.addComment,
			"wrap":    m.wrap,
			"":        m.check,
		})
	})
}

// The model's alphabets.
var (
	voidTags        = []string{"br", "img"}
	containerTags   = []string{"div", "span", "p", "b"}
	allTags         = []string{"div", "span", "p", "b", "br", "img"}
	ids             = []string{"a", "b"}
	classNames      = []string{"x", "y", "z"}
	texts           = []string{"t", "1 > 0", "&amp;", "&lt;p&gt;"}
	comments        = []string{"c", ` <p id="a" class="x"> `}
	extraValues     = []string{"1", "a > b", "it's", "&amp;"}
	selectorTags    = []string{"div", "span", "p", "b", "br", "img", "em"}
	selectorIDs     = []string{"a", "b", "c"}
	selectorClasses = []string{"x", "y", "z", "w"}
)

// model is a document as a tree of nodes, rendered as HTML by each check.
type model struct {
	top        []*node
	all        []*node // every node, in the order of creation
	containers []*node // the elements with room for children, in the order of creation
}

// node is an element, a text or a comment of the model.
type node struct {
	tag      string // lower case; empty for a text or a comment
	id       string
	classes  []string
	extra    string // the value of data-v as written; empty for none
	text     string // the text of a text or a comment, as written
	comment  bool
	look     look
	parent   *node
	children []*node
}

// look is the way the renderer writes an element's tags.
type look struct {
	upper    bool   // the start tag's name in upper case
	endUpper bool   // the end tag's name in upper case
	quote    string // `"`, `'` or "" for none, where a value allows it
	gap      string // the white space before each attribute
	classGap string // the white space between two classes
	idLast   bool   // the id after the class
	tail     string // the white space before a start tag's >
	slash    string // the end of a void element's start tag
}

func (m *model) addElement(t *rapid.T) {
	n := drawElement(t, allTags)
	m.insert(t, n)
	m.record(n)
}

func (m *model) addText(t *rapid.T) {
	n := newTextNode(rapid.SampledFrom(texts).Draw(t, "text"), false)
	m.insert(t, n)
	m.record(n)
}

func (m *model) addComment(t *rapid.T) {
	n := newTextNode(rapid.SampledFrom(comments).Draw(t, "comment"), true)
	m.insert(t, n)
	m.record(n)
}

// wrap puts a drawn node inside a new element, in the node's place. It
// nests elements deeper than insert.
func (m *model) wrap(t *rapid.T) {
	if len(m.all) == 0 {
		t.Skip("no node to wrap")
	}
	inner := rapid.SampledFrom(m.all).Draw(t, "inner")
	outer := drawElement(t, containerTags)
	siblings := m.siblingsOf(inner)
	(*siblings)[slices.Index(*siblings, inner)] = outer
	outer.parent, inner.parent = inner.parent, outer
	outer.children = []*node{inner}
	m.record(outer)
}

// insert puts a node among the children of a drawn element, or at the
// document's top.
func (m *model) insert(t *rapid.T, n *node) {
	if i := rapid.IntRange(-1, len(m.containers)-1).Draw(t, "parent"); i >= 0 {
		n.parent = m.containers[i]
	}
	siblings := m.siblingsOf(n)
	at := rapid.IntRange(0, len(*siblings)).Draw(t, "at")
	*siblings = slices.Insert(*siblings, at, n)
}

// record adds a new node to the model's lists.
func (m *model) record(n *node) {
	m.all = append(m.all, n)
	if n.tag != "" && !slices.Contains(voidTags, n.tag) {
		m.containers = append(m.containers, n)
	}
}

// siblingsOf returns the list of the node's parent, or the document's top.
func (m *model) siblingsOf(n *node) *[]*node {
	if n.parent == nil {
		return &m.top
	}
	return &n.parent.children
}

// newTextNode creates a text, or a comment, with no parent.
func newTextNode(text string, comment bool) *node {
	var n node
	n.text = text
	n.comment = comment
	return &n
}

// drawElement returns an element of a drawn tag, parts and look.
func drawElement(t *rapid.T, tags []string) *node {
	return &node{
		text:     "",
		comment:  false,
		parent:   nil,
		children: nil,
		tag:      rapid.SampledFrom(tags).Draw(t, "tag"),
		id:       rapid.SampledFrom(append([]string{""}, ids...)).Draw(t, "id"),
		classes:  rapid.SliceOfNDistinct(rapid.SampledFrom(classNames), 0, len(classNames), rapid.ID[string]).Draw(t, "classes"),
		extra:    rapid.SampledFrom(append([]string{""}, extraValues...)).Draw(t, "extra"),
		look: look{
			upper:    rapid.Bool().Draw(t, "upper"),
			endUpper: rapid.Bool().Draw(t, "endUpper"),
			quote:    rapid.SampledFrom([]string{`"`, `'`, ""}).Draw(t, "quote"),
			gap:      rapid.SampledFrom([]string{" ", "  ", "\n\t"}).Draw(t, "gap"),
			classGap: rapid.SampledFrom([]string{" ", "  ", "\t", "\n"}).Draw(t, "classGap"),
			idLast:   rapid.Bool().Draw(t, "idLast"),
			tail:     rapid.SampledFrom([]string{"", " "}).Draw(t, "tail"),
			slash:    rapid.SampledFrom([]string{">", "/>", " />"}).Draw(t, "slash"),
		},
	}
}

// check renders the model and compares the parsed document with it: its
// elements, a path to one of them, and a random selector.
func (m *model) check(t *rapid.T) {
	r := m.render()
	doc := mustParseHTML(t, r.src)
	checkElements(t, doc, r)
	if len(r.order) > 0 {
		target := rapid.SampledFrom(r.order).Draw(t, "target")
		path := drawPathTo(t, target)
		text := drawText(t, path)
		got := selectOuter(t, doc, text)
		if !slices.Contains(got, r.outer[target]) {
			t.Fatalf("%q selects %v, without its target at %v in\n%s", text, got, r.outer[target], r.src)
		}
		compareSelection(t, text, got, r.selected(path), r.src)
	}
	sel := drawSelector(t)
	text := drawText(t, sel)
	compareSelection(t, text, selectOuter(t, doc, text), r.selected(sel), r.src)
}

// checkElements requires the document's elements to be the model's, with
// their tags, attributes and ranges.
func checkElements(t *rapid.T, doc cssq.Document, r rendered) {
	byOuter := map[cssq.Range]cssq.Element{}
	for _, tag := range allTags {
		for _, e := range doc.Select(mustParseSelector(t, tag)) {
			byOuter[e.Outer()] = e
		}
	}
	if len(byOuter) != len(r.order) {
		t.Fatalf("the document has %d elements, want %d in\n%s", len(byOuter), len(r.order), r.src)
	}
	for _, n := range r.order {
		e, ok := byOuter[r.outer[n]]
		if !ok {
			t.Fatalf("no element at %v, want a <%s> in\n%s", r.outer[n], n.tag, r.src)
		}
		inner := r.inner[n]
		if e.Tag() != n.tag || e.Inner() != inner || e.InnerHTML() != r.src[inner.Start:inner.End] {
			t.Fatalf("the element at %v has the tag %q, the inner range %v and the inner HTML %q; want %q, %v in\n%s",
				r.outer[n], e.Tag(), e.Inner(), e.InnerHTML(), n.tag, inner, r.src)
		}
		checkAttr(t, e, "id", n.id, r.src)
		checkAttr(t, e, "class", strings.Join(n.classes, n.look.classGap), r.src)
		checkAttr(t, e, "data-v", html.UnescapeString(n.extra), r.src)
	}
}

// checkAttr requires the attribute's value, or no attribute for an empty
// want.
func checkAttr(t *rapid.T, e cssq.Element, name, want, src string) {
	if got, ok := e.Attr(name); got != want || ok != (want != "") {
		t.Fatalf("the element at %v has the %s %q, %v; want %q in\n%s", e.Outer(), name, got, ok, want, src)
	}
}

// compareSelection requires the ranges of a selection to be the model's.
func compareSelection(t *rapid.T, text string, got, want []cssq.Range, src string) {
	if !slices.Equal(got, want) {
		t.Fatalf("%q selects %v, want %v in\n%s", text, got, want, src)
	}
}

// selectOuter returns the outer ranges of the selection by the selector's
// text.
func selectOuter(t *rapid.T, doc cssq.Document, text string) []cssq.Range {
	var ranges []cssq.Range
	for _, e := range doc.Select(mustParseSelector(t, text)) {
		ranges = append(ranges, e.Outer())
	}
	return ranges
}

// rendered is the model's HTML, with the ranges of each element.
type rendered struct {
	src   string
	order []*node // the elements in document order
	outer map[*node]cssq.Range
	inner map[*node]cssq.Range
}

// render writes the model as HTML.
func (m *model) render() rendered {
	r := rendered{outer: map[*node]cssq.Range{}, inner: map[*node]cssq.Range{}, src: "", order: nil}
	var b strings.Builder
	var write func(n *node)
	write = func(n *node) {
		switch {
		case n.comment:
			b.WriteString("<!--" + n.text + "-->")
		case n.tag == "":
			b.WriteString(n.text)
		default:
			r.order = append(r.order, n)
			start := b.Len()
			b.WriteString(startTag(n))
			inner := b.Len()
			for _, c := range n.children {
				write(c)
			}
			r.inner[n] = cssq.Range{Start: inner, End: b.Len()}
			if !slices.Contains(voidTags, n.tag) {
				b.WriteString("</" + caseOf(n.tag, n.look.endUpper) + ">")
			}
			r.outer[n] = cssq.Range{Start: start, End: b.Len()}
		}
	}
	for _, n := range m.top {
		write(n)
	}
	r.src = b.String()
	return r
}

// startTag writes an element's start tag in the element's look.
func startTag(n *node) string {
	var attrs []string
	if n.id != "" {
		attrs = append(attrs, attribute("id", n.id, n.look.quote))
	}
	if len(n.classes) > 0 {
		attrs = append(attrs, attribute("class", strings.Join(n.classes, n.look.classGap), n.look.quote))
	}
	if n.look.idLast {
		slices.Reverse(attrs)
	}
	if n.extra != "" {
		attrs = append(attrs, attribute("data-v", n.extra, n.look.quote))
	}
	tag := "<" + caseOf(n.tag, n.look.upper)
	for _, a := range attrs {
		tag += n.look.gap + a
	}
	switch {
	case !slices.Contains(voidTags, n.tag):
		return tag + n.look.tail + ">"
	case n.look.slash == "/>" && len(attrs) > 0 && !strings.HasSuffix(tag, `"`) && !strings.HasSuffix(tag, "'"):
		return tag + " />" // a value without quotes would take the slash
	}
	return tag + n.look.slash
}

// attribute writes name=value in the quote, or in double quotes where the
// value needs them.
func attribute(name, value, quote string) string {
	switch {
	case quote == "" && strings.ContainsAny(value, " \t\n\"'=<>`"):
		quote = `"`
	case quote == "'" && strings.Contains(value, "'"):
		quote = `"`
	}
	return name + "=" + quote + value + quote
}

func caseOf(tag string, upper bool) string {
	if upper {
		return strings.ToUpper(tag)
	}
	return tag
}

// selector is a selector of the model: compounds, joined by > or by white
// space.
type selector struct {
	compounds []compound
	child     []bool // child[i] joins compounds[i] and compounds[i+1] with >
}

// compound is one compound of a selector. A part left empty matches every
// element.
type compound struct {
	tag     string
	id      string
	classes []string
}

// selected returns the outer ranges of the elements matching the selector,
// by the model's rules.
func (r rendered) selected(s selector) []cssq.Range {
	var ranges []cssq.Range
	for _, n := range r.order {
		if s.matches(n, len(s.compounds)-1) {
			ranges = append(ranges, r.outer[n])
		}
	}
	return ranges
}

// matches reports whether the node and its ancestors match the compounds up
// to i, as CSS defines it: from the right, with any ancestor for white space
// and the parent for >.
func (s selector) matches(n *node, i int) bool {
	if !s.compounds[i].matches(n) {
		return false
	}
	if i == 0 {
		return true
	}
	if s.child[i-1] {
		return n.parent != nil && s.matches(n.parent, i-1)
	}
	for p := n.parent; p != nil; p = p.parent {
		if s.matches(p, i-1) {
			return true
		}
	}
	return false
}

func (c compound) matches(n *node) bool {
	if c.tag != "" && c.tag != n.tag || c.id != "" && c.id != n.id {
		return false
	}
	for _, class := range c.classes {
		if !slices.Contains(n.classes, class) {
			return false
		}
	}
	return true
}

// drawSelector returns a selector of up to three compounds from the
// selector alphabets.
func drawSelector(t *rapid.T) selector {
	var s selector
	for i := range rapid.IntRange(1, 3).Draw(t, "compounds") {
		if i > 0 {
			s.child = append(s.child, rapid.Bool().Draw(t, "child"))
		}
		c := compound{
			tag:     rapid.SampledFrom(append([]string{""}, selectorTags...)).Draw(t, "tag"),
			id:      rapid.SampledFrom(append([]string{""}, selectorIDs...)).Draw(t, "id"),
			classes: rapid.SliceOfNDistinct(rapid.SampledFrom(selectorClasses), 0, 2, rapid.ID[string]).Draw(t, "classes"),
		}
		if c.tag == "" && c.id == "" && len(c.classes) == 0 {
			c.tag = "div"
		}
		s.compounds = append(s.compounds, c)
	}
	return s
}

// drawPathTo returns a selector of the element and some of its ancestors,
// each by some of its own parts, so the element is among its matches.
func drawPathTo(t *rapid.T, n *node) selector {
	var ancestors []*node // the parent first
	for p := n.parent; p != nil; p = p.parent {
		ancestors = append(ancestors, p)
	}
	s := selector{compounds: []compound{drawPartsOf(t, n)}, child: nil}
	parent := 0 // the index in ancestors of the parent of the leftmost compound's element
	for parent < len(ancestors) && rapid.Bool().Draw(t, "longer") {
		k := rapid.IntRange(parent, len(ancestors)-1).Draw(t, "ancestor")
		child := k == parent && rapid.Bool().Draw(t, "child")
		s.compounds = slices.Insert(s.compounds, 0, drawPartsOf(t, ancestors[k]))
		s.child = slices.Insert(s.child, 0, child)
		parent = k + 1
	}
	return s
}

// drawPartsOf returns a compound of some of the element's own parts, at
// least one.
func drawPartsOf(t *rapid.T, n *node) compound {
	var c compound
	if rapid.Bool().Draw(t, "withTag") {
		c.tag = n.tag
	}
	if n.id != "" && rapid.Bool().Draw(t, "withID") {
		c.id = n.id
	}
	for _, class := range n.classes {
		if rapid.Bool().Draw(t, "withClass") {
			c.classes = append(c.classes, class)
		}
	}
	if c.tag == "" && c.id == "" && len(c.classes) == 0 {
		c.tag = n.tag
	}
	return c
}

// drawText writes a selector with drawn white space, drawn case of its tags
// and a drawn order of its ids and classes.
func drawText(t *rapid.T, s selector) string {
	var b strings.Builder
	b.WriteString(rapid.SampledFrom([]string{"", " "}).Draw(t, "lead"))
	for i, c := range s.compounds {
		switch {
		case i == 0:
		case s.child[i-1]:
			b.WriteString(rapid.SampledFrom([]string{">", " > ", " >", "> "}).Draw(t, "childText"))
		default:
			b.WriteString(rapid.SampledFrom([]string{" ", "  ", "\n"}).Draw(t, "descendantText"))
		}
		var parts []string
		if c.id != "" {
			parts = append(parts, "#"+c.id)
		}
		for _, class := range c.classes {
			parts = append(parts, "."+class)
		}
		if len(parts) > 1 {
			parts = rapid.Permutation(parts).Draw(t, "order")
		}
		b.WriteString(caseOf(c.tag, rapid.Bool().Draw(t, "upperTag")) + strings.Join(parts, ""))
	}
	b.WriteString(rapid.SampledFrom([]string{"", " "}).Draw(t, "trail"))
	return b.String()
}
