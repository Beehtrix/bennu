package cssq

import (
	"errors"
	"fmt"
	"html"
	"strings"
)

// ParseHTML reads HTML as templ writes it, and repairs no markup.
func ParseHTML(src string) (Document, error) {
	var nodes []node
	var open []int // the indexes of the open elements, the innermost last
	for at := 0; ; {
		next := strings.IndexByte(src[at:], '<')
		if next < 0 {
			break
		}
		at += next
		switch {
		case strings.HasPrefix(src[at:], "<!--"):
			end := strings.Index(src[at+len("<!--"):], "-->")
			if end < 0 {
				return Document{}, errorAt(src, at, "the comment has no end")
			}
			at += len("<!--") + end + len("-->")
		case strings.HasPrefix(src[at:], "<!"):
			end, err := doctypeEnd(src, at)
			if err != nil {
				return Document{}, err
			}
			at = end
		case strings.HasPrefix(src[at:], "</"):
			name, end, err := readEndTag(src, at)
			if err != nil {
				return Document{}, err
			}
			if err := checkClose(src, at, name, nodes, open); err != nil {
				return Document{}, err
			}
			closed := &nodes[open[len(open)-1]]
			closed.inner.End, closed.outer.End = at, end
			open = open[:len(open)-1]
			at = end
		default:
			t, err := readStartTag(src, at)
			if err != nil {
				return Document{}, err
			}
			n := newNode(t, at, parentOf(open))
			switch {
			case t.selfClosing || voidElements[t.name]:
			case rawTextElements[t.name]:
				start, end, ok := rawTextEnd(src, t.end, t.name)
				if !ok {
					return Document{}, errorAt(src, at, "<"+t.name+"> has no end tag")
				}
				n.inner.End, n.outer.End = start, end
			default:
				open = append(open, len(nodes))
			}
			nodes = append(nodes, n)
			at = n.outer.End
		}
	}
	if len(open) > 0 {
		n := nodes[open[len(open)-1]]
		return Document{}, errorAt(src, n.outer.Start, "<"+n.tag+"> has no end tag")
	}
	return Document{src: src, nodes: nodes}, nil
}

// voidElements are the elements without content and without an end tag.
var voidElements = map[string]bool{
	"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true, "img": true,
	"input": true, "link": true, "meta": true, "source": true, "track": true, "wbr": true,
}

// rawTextElements are the elements with text in place of tags.
var rawTextElements = map[string]bool{"script": true, "style": true}

// startTag is a start tag as the text writes it.
type startTag struct {
	name        string // lower case
	attrs       []Attribute
	end         int  // the offset after its >
	selfClosing bool // it ends with />
}

// readStartTag reads the start tag at the offset of its <.
func readStartTag(src string, at int) (startTag, error) {
	i := at + 1
	if i == len(src) || !isLetter(src[i]) {
		return startTag{}, errorAt(src, at, "a < starts no tag")
	}
	j := i
	for j < len(src) && isNameByte(src[j]) {
		j++
	}
	t := startTag{name: asciiLower(src[i:j]), attrs: nil, end: 0, selfClosing: false}
	for i = j; ; {
		k := skipSpace(src, i)
		switch {
		case k == len(src):
			return startTag{}, errorAt(src, at, "the start tag <"+t.name+" has no >")
		case src[k] == '>':
			t.end = k + 1
			return t, nil
		case strings.HasPrefix(src[k:], "/>"):
			t.end, t.selfClosing = k+len("/>"), true
			return t, nil
		}
		a, next, err := readAttribute(src, k)
		if err != nil {
			return startTag{}, errorAt(src, at, "the start tag <"+t.name+" has "+err.Error())
		}
		if _, repeated := attr(t.attrs, a.Name); !repeated {
			t.attrs = append(t.attrs, a)
		}
		i = next
	}
}

// readAttribute reads the attribute at the offset: a name, and a value
// after = in quotes or without them. It returns the offset after it.
func readAttribute(src string, at int) (Attribute, int, error) {
	end := at
	for end < len(src) && !isSpace(src[end]) && !strings.ContainsRune(`/>="'<`, rune(src[end])) {
		end++
	}
	if end == at {
		return Attribute{}, 0, fmt.Errorf("%q in the place of an attribute", src[at])
	}
	a := Attribute{Name: asciiLower(src[at:end]), Value: ""}
	eq := skipSpace(src, end)
	if eq == len(src) || src[eq] != '=' {
		return a, end, nil
	}
	v := skipSpace(src, eq+1)
	if v == len(src) {
		return Attribute{}, 0, errors.New("an attribute without its value")
	}
	if q := src[v]; q == '"' || q == '\'' {
		closing := strings.IndexByte(src[v+1:], q)
		if closing < 0 {
			return Attribute{}, 0, errors.New("a value without its closing quote")
		}
		a.Value = html.UnescapeString(src[v+1 : v+1+closing])
		return a, v + 1 + closing + 1, nil
	}
	valueEnd := v
	for valueEnd < len(src) && !isSpace(src[valueEnd]) && src[valueEnd] != '>' {
		valueEnd++
	}
	if raw := src[v:valueEnd]; strings.ContainsAny(raw, "\"'<=`") {
		return Attribute{}, 0, fmt.Errorf("the value %s without quotes", raw)
	}
	a.Value = html.UnescapeString(src[v:valueEnd])
	return a, valueEnd, nil
}

// readEndTag reads the end tag at the offset of its </, and returns its
// name and the offset after its >.
func readEndTag(src string, at int) (string, int, error) {
	i := at + len("</")
	j := i
	for j < len(src) && isNameByte(src[j]) {
		j++
	}
	if j == i || !isLetter(src[i]) {
		return "", 0, errorAt(src, at, "a </ starts no end tag")
	}
	name := asciiLower(src[i:j])
	k := skipSpace(src, j)
	if k == len(src) || src[k] != '>' {
		return "", 0, errorAt(src, at, "the end tag </"+name+" has no >")
	}
	return name, k + 1, nil
}

// checkClose returns an error unless the end tag at the offset closes the
// innermost open element.
func checkClose(src string, at int, name string, nodes []node, open []int) error {
	switch {
	case voidElements[name]:
		return errorAt(src, at, "the void element "+name+" has no end tag")
	case len(open) == 0:
		return errorAt(src, at, "</"+name+"> closes no element")
	case nodes[open[len(open)-1]].tag != name:
		return errorAt(src, at, "</"+name+"> closes <"+nodes[open[len(open)-1]].tag+">")
	}
	return nil
}

// parentOf returns the innermost open element, or -1 at the top.
func parentOf(open []int) int {
	if len(open) == 0 {
		return -1
	}
	return open[len(open)-1]
}

// doctypeEnd returns the offset after the doctype at the offset of its <!.
func doctypeEnd(src string, at int) (int, error) {
	const doctype = "<!doctype"
	if len(src)-at < len(doctype) || !strings.EqualFold(src[at:at+len(doctype)], doctype) {
		return 0, errorAt(src, at, "a <! starts no comment and no doctype")
	}
	end := strings.IndexByte(src[at:], '>')
	if end < 0 {
		return 0, errorAt(src, at, "the doctype has no >")
	}
	return at + end + 1, nil
}

// rawTextEnd returns the offsets of the end tag of a script or a style,
// with its raw text from the offset on. It reports false without one.
func rawTextEnd(src string, from int, name string) (start, end int, ok bool) {
	for i := from; ; {
		j := strings.Index(src[i:], "</")
		if j < 0 {
			return 0, 0, false
		}
		start = i + j
		k := start + len("</") + len(name)
		if k <= len(src) && strings.EqualFold(src[start+len("</"):k], name) {
			if e := skipSpace(src, k); e < len(src) && src[e] == '>' {
				return start, e + 1, true
			}
		}
		i = start + len("</")
	}
}

// errorAt returns an error at the offset's line and column, both counted
// from one, the column in bytes.
func errorAt(src string, at int, msg string) error {
	line := 1 + strings.Count(src[:at], "\n")
	col := at - strings.LastIndexByte(src[:at], '\n')
	return fmt.Errorf("cssq: %d:%d: %s", line, col, msg)
}
