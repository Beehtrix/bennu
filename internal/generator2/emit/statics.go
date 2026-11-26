package emit

import (
	"fmt"
	"strings"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/internal/generr"
)

// collectStatics returns the static parts of the nodes' HTML, as templ
// renders it: the markup cut at each slot. It returns an error for a node
// that the emitter does not support.
//
//	<p id="count">{ c.Count }</p>    "<p id=\"count\">", "</p>"
func collectStatics(nodes []parser.Node) ([]string, error) {
	nodes = withoutWhitespace(nodes)
	statics := []string{""}
	for i, n := range nodes {
		parts, err := nodeStatics(n)
		if err != nil {
			return nil, err
		}
		statics = joinStatics(statics, parts)
		if i+1 < len(nodes) && needsSpaceBetween(n, nodes[i+1]) {
			statics = joinStatics(statics, []string{" "})
		}
	}
	return statics, nil
}

// nodeStatics returns the static parts of one node: one part for static
// markup, two empty parts for an expression or a call, which is a slot
// alone.
func nodeStatics(n parser.Node) ([]string, error) {
	switch n := n.(type) {
	case *parser.Text:
		return []string{n.Value}, nil
	case *parser.DocType:
		return []string{"<!doctype " + n.Value + ">"}, nil
	case *parser.HTMLComment:
		return []string{"<!--" + n.Contents + "-->"}, nil
	case *parser.StringExpression, *parser.TemplElementExpression:
		return []string{"", ""}, nil
	case *parser.Element:
		return elementStatics(n)
	}
	// TODO(bilus): Add support for branches, loops, Go code and raw elements.
	return nil, fmt.Errorf("a node of the kind %T is not supported", n)
}

// elementStatics returns the static parts of an element: its tag with its
// attributes, its children, and its closing tag unless it is void and
// empty. A handler attribute's value is a slot.
//
//	<button id="inc" phx-click={ c.Inc }>+</button>
//
//	"<button id=\"inc\" phx-click=\"", "\">+</button>"
func elementStatics(n *parser.Element) ([]string, error) {
	statics := []string{"<" + n.Name}
	for _, a := range n.Attributes {
		parts, err := attributeStatics(n, a)
		if err != nil {
			return nil, err
		}
		statics = joinStatics(statics, parts)
	}
	statics = joinStatics(statics, []string{">"})
	if n.IsVoidElement() && len(n.Children) == 0 {
		return statics, nil
	}
	children, err := collectStatics(n.Children)
	if err != nil {
		return nil, err
	}
	return joinStatics(joinStatics(statics, children), []string{"</" + n.Name + ">"}), nil
}

// attributeStatics returns the static parts of one attribute of an
// element.
func attributeStatics(n *parser.Element, a parser.Attribute) ([]string, error) {
	switch a := a.(type) {
	case *parser.BoolConstantAttribute:
		return []string{" " + a.Key.String()}, nil
	case *parser.ConstantAttribute:
		quote := `"`
		if a.SingleQuote {
			quote = "'"
		}
		return []string{" " + a.Key.String() + "=" + quote + constantValue(a) + quote}, nil
	case *parser.ExpressionAttribute:
		// TODO(bilus): Add support for an expression in class, style and
		// script attributes.
		key := a.Key.String()
		if !strings.HasPrefix(key, "phx-") && !isValueAttribute(n, a) && !isURLAttribute(n, key) {
			return nil, generr.NewSyntaxError(a.Expression.Range.From, "the attribute %s with an expression is not supported", a.Key.String())
		}
		return []string{" " + a.Key.String() + `="`, `"`}, nil
	}
	// TODO(bilus): Add support for boolean, conditional and spread attributes.
	return nil, generr.NewSyntaxError(n.Range.From, "an attribute of the kind %T is not supported", a)
}

// isValueAttribute reports whether templ writes the attribute's expression as
// escaped text between quotes.
//
//	<p title={ c.Title }>           true
//	<button phx-click={ c.Inc }>    false, a handler
//	<a href={ c.Link }>             false, templ sanitizes a URL
//	<p class={ "a", "b" }>          false, a list of classes
func isValueAttribute(el *parser.Element, a *parser.ExpressionAttribute) bool {
	key := a.Key.String()
	switch {
	case strings.HasPrefix(key, "phx-"):
		return false
	case key == "class", key == "style":
		return false
	case strings.HasPrefix(key, "on"), strings.HasPrefix(key, "hx-on:"):
		return false // templ's script attributes
	}
	return !isURLAttribute(el, key)
}

// isURLAttribute reports whether templ passes the attribute's value through
// its URL sanitizer. The list is templ's own.
//
//	<a href={ c.Link }>       true
//	<img src={ c.Picture }>   false
func isURLAttribute(el *parser.Element, key string) bool {
	switch el.Name {
	case "a", "link":
		return key == "href"
	case "form":
		return key == "action"
	case "object":
		return key == "data"
	}
	return false
}

// joinStatics returns the static parts of one piece of markup followed by
// another: the last part of the first continues in the first part of the
// second.
//
//	"<p>", ""  then  "</p>"    "<p>", "</p>"
func joinStatics(a, b []string) []string {
	joined := append([]string{}, a[:len(a)-1]...)
	joined = append(joined, a[len(a)-1]+b[0])
	return append(joined, b[1:]...)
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
//	{ a } { b }          a space
//	<p>a</p> <p>b</p>    no space, p is a block element
func needsSpaceBetween(n, next parser.Node) bool {
	trailer, ok := n.(parser.WhitespaceTrailer)
	return ok && trailer.Trailing() != parser.SpaceNone && isInline(n) && isInline(next)
}

// isInline reports whether the node is text, an expression that renders as
// text, or an inline element.
func isInline(n parser.Node) bool {
	switch n := n.(type) {
	case *parser.Text, *parser.StringExpression:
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
