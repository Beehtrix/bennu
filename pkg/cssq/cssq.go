// Package cssq finds elements of an HTML text by basic CSS selectors without
// repairing the HTML (other CSS libraries are mostly based on golang.org/x/net
// which does not preserve the text and does not return the original positions
// of matched elements, which is important for bennu tests).
package cssq

import (
	"slices"
	"strings"
)

// Document is an HTML text with its elements.
type Document struct {
	src   string
	nodes []node // in document order
}

// Element is one HTML element of a document.
type Element struct {
	src  string
	node *node // nil in a zero Element
}

// Selector selects elements by tag, id and class, as descendants or children.
type Selector struct {
	compounds []compound
	child     []bool // child[i] joins compounds[i] and compounds[i+1] with >
}

// Attribute is one attribute of an element, with its value unescaped.
type Attribute struct {
	Name, Value string
}

// Range is a part of a document's text, by byte offsets.
type Range struct {
	Start, End int
}

// Select returns the elements matching the selector, in document order.
func (d Document) Select(s Selector) []Element {
	if len(s.compounds) == 0 {
		return nil
	}
	var found []Element
	for i := range d.nodes {
		if s.matches(d.nodes, i, len(s.compounds)-1) {
			found = append(found, Element{src: d.src, node: &d.nodes[i]})
		}
	}
	return found
}

// Tag returns the element's name in lower case.
func (e Element) Tag() string {
	if e.node == nil {
		return ""
	}
	return e.node.tag
}

// Attr returns the value of the named attribute; its name can be in any case.
func (e Element) Attr(name string) (string, bool) {
	if e.node == nil {
		return "", false
	}
	return attr(e.node.attrs, asciiLower(name))
}

// Attributes returns the element's attributes in the order of the text, without repeats.
func (e Element) Attributes() []Attribute {
	if e.node == nil {
		return nil
	}
	return slices.Clone(e.node.attrs)
}

// Outer returns the range from the start tag's < to the end tag's >.
func (e Element) Outer() Range {
	if e.node == nil {
		return zeroRange
	}
	return e.node.outer
}

// Inner returns the range between the element's start tag and end tag.
func (e Element) Inner() Range {
	if e.node == nil {
		return zeroRange
	}
	return e.node.inner
}

// InnerHTML returns the text between the element's start tag and end tag.
func (e Element) InnerHTML() string {
	if e.node == nil {
		return ""
	}
	return e.src[e.node.inner.Start:e.node.inner.End]
}

// node is one element of a document. An element without content, void or
// self-closing, has an empty inner range at the end of its start tag.
type node struct {
	tag     string // lower case
	attrs   []Attribute
	id      string
	classes []string
	outer   Range
	inner   Range
	parent  int // the parent's index in the document's nodes, -1 at the top
}

// newNode returns the element of a start tag at the offset. Its ranges end
// at the start tag's end, until an end tag moves them.
func newNode(t startTag, start, parent int) node {
	id, _ := attr(t.attrs, "id")
	class, _ := attr(t.attrs, "class")
	return node{
		tag:     t.name,
		attrs:   t.attrs,
		id:      id,
		classes: strings.FieldsFunc(class, func(r rune) bool { return strings.ContainsRune(" \t\n\r\f", r) }),
		outer:   Range{Start: start, End: t.end},
		inner:   Range{Start: t.end, End: t.end},
		parent:  parent,
	}
}

// compound is one compound of a selector: a tag, ids and classes. A tag
// left empty matches every tag.
type compound struct {
	tag     string // lower case
	ids     []string
	classes []string
}

// matches reports whether the element at i matches the compound c, and one
// of its ancestors the compounds before c: any ancestor for white space,
// the parent for >.
func (s Selector) matches(nodes []node, i, c int) bool {
	if !s.compounds[c].matches(nodes[i]) {
		return false
	}
	if c == 0 {
		return true
	}
	p := nodes[i].parent
	if s.child[c-1] {
		return p >= 0 && s.matches(nodes, p, c-1)
	}
	for ; p >= 0; p = nodes[p].parent {
		if s.matches(nodes, p, c-1) {
			return true
		}
	}
	return false
}

func (c compound) matches(n node) bool {
	if c.tag != "" && c.tag != n.tag {
		return false
	}
	for _, id := range c.ids {
		if id != n.id {
			return false
		}
	}
	for _, class := range c.classes {
		if !slices.Contains(n.classes, class) {
			return false
		}
	}
	return true
}

// attr returns the value of the attribute with the lower-case name.
func attr(attrs []Attribute, name string) (string, bool) {
	for _, a := range attrs {
		if a.Name == name {
			return a.Value, true
		}
	}
	return "", false
}

// asciiLower returns s with its ASCII letters in lower case, and every
// other byte unchanged.
func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// isSpace reports whether the byte is white space in HTML and in CSS.
func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f'
}

// skipSpace returns the offset of the first byte from i on that is no
// white space.
func skipSpace(s string, i int) int {
	for i < len(s) && isSpace(s[i]) {
		i++
	}
	return i
}

func isLetter(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

func isDigit(c byte) bool {
	return '0' <= c && c <= '9'
}

// isNameByte reports whether the byte may stand in a tag's name after its
// first letter.
func isNameByte(c byte) bool {
	return isLetter(c) || isDigit(c) || c == '-'
}

// zeroRange is the range of an Element that holds no node.
var zeroRange Range
