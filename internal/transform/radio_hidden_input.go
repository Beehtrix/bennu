// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform

import (
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/a-h/templ/parser/v2/visitor"
	"github.com/bilus/bennu/internal/gosrc"
)

// radioHiddenInput puts a hidden empty input before each radio name's first radio.
func radioHiddenInput() Transform {
	return newTransform("radio-hidden-input", func(tf *parser.TemplateFile, _ gosrc.Package) error {
		v := visitor.New()
		walkElement := v.Element
		v.Element = func(n *parser.Element) error {
			if n.Name == "form" {
				n.Children = withRadioInputs(n.Children)
			}
			return walkElement(n)
		}
		return tf.Visit(v)
	})
}

// withRadioInputs adds a hidden empty input for each radio name lacking one.
func withRadioInputs(nodes []parser.Node) []parser.Node {
	var names []string
	hidden := map[string]bool{}
	eachInput(nodes, func(e *parser.Element) {
		name := constantAttribute(e, "name")
		switch constantAttribute(e, "type") {
		case "radio":
			if name != "" && !slices.Contains(names, name) {
				names = append(names, name)
			}
		case "hidden":
			hidden[name] = true
		}
	})
	for _, name := range names {
		if !hidden[name] {
			nodes = insertRadioInput(nodes, name, emptyInput(name, sharedDisabled(nodes, name)...))
		}
	}
	return nodes
}

// insertRadioInput inserts in before the first radio, inside the innermost common container.
func insertRadioInput(nodes []parser.Node, name string, in *parser.Element) []parser.Node {
	holds := func(n parser.Node) bool { return holdsRadio(n, name) }
	at := slices.IndexFunc(nodes, holds)
	if at < 0 {
		return nodes
	}
	if !slices.ContainsFunc(nodes[at+1:], holds) {
		if inner, ok := innerNodes(nodes[at], holds); ok {
			*inner = insertRadioInput(*inner, name, in)
			return nodes
		}
	}
	return slices.Insert(nodes, at, parser.Node(in))
}

// innerNodes returns n's child nodes, or false for a radio and a for.
func innerNodes(n parser.Node, holds func(parser.Node) bool) (*[]parser.Node, bool) {
	switch n := n.(type) {
	case *parser.Element:
		return &n.Children, n.Name != "input"
	case *parser.IfExpression:
		return onlyHolder(branchesOf(n), holds)
	case *parser.SwitchExpression:
		var cases []*[]parser.Node
		for i := range n.Cases {
			cases = append(cases, &n.Cases[i].Children)
		}
		return onlyHolder(cases, holds)
	}
	return nil, false
}

// onlyHolder returns the only list holding radios, or false for none or several.
func onlyHolder(lists []*[]parser.Node, holds func(parser.Node) bool) (*[]parser.Node, bool) {
	var found *[]parser.Node
	for _, l := range lists {
		if !slices.ContainsFunc(*l, holds) {
			continue
		}
		if found != nil {
			return nil, false
		}
		found = l
	}
	return found, found != nil
}

// holdsRadio reports whether n is or contains a radio with the name.
func holdsRadio(n parser.Node, name string) bool {
	found := false
	eachInput([]parser.Node{n}, func(e *parser.Element) { found = found || isRadio(e, name) })
	return found
}

// isRadio reports whether e is a radio with the name.
func isRadio(e *parser.Element, name string) bool {
	return constantAttribute(e, "type") == "radio" && constantAttribute(e, "name") == name
}

// sharedDisabled returns the disabled attribute common to every radio of the name, or none.
func sharedDisabled(nodes []parser.Node, name string) []parser.Attribute {
	var shared parser.Attribute
	var text string
	same := true
	eachInput(nodes, func(e *parser.Element) {
		if !same || !isRadio(e, name) {
			return
		}
		d, ok := disabledAttribute(e)
		if !ok {
			same = false
			return
		}
		var b strings.Builder
		_ = d.Write(&b, 0) // writing to a strings.Builder never fails
		if shared == nil {
			shared, text = d, b.String()
			return
		}
		same = b.String() == text
	})
	if !same || shared == nil {
		return nil
	}
	return []parser.Attribute{shared}
}

// eachInput calls fn for each input among the nodes, through elements and the bodies of for, if and switch.
func eachInput(nodes []parser.Node, fn func(*parser.Element)) {
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.Element:
			if n.Name == "input" {
				fn(n)
			}
			eachInput(n.Children, fn)
		case *parser.ForExpression:
			eachInput(n.Children, fn)
		case *parser.IfExpression:
			for _, branch := range branchesOf(n) {
				eachInput(*branch, fn)
			}
		case *parser.SwitchExpression:
			for _, c := range n.Cases {
				eachInput(c.Children, fn)
			}
		}
	}
}

// emptyInput returns a hidden input sending an empty value, with the extra attributes.
func emptyInput(name string, extra ...parser.Attribute) *parser.Element {
	return &parser.Element{
		Name: "input",
		Attributes: append([]parser.Attribute{
			&parser.ConstantAttribute{Key: parser.ConstantAttributeKey{Name: "type"}, Value: "hidden"},
			&parser.ConstantAttribute{Key: parser.ConstantAttributeKey{Name: "name"}, Value: name},
			&parser.ConstantAttribute{Key: parser.ConstantAttributeKey{Name: "value"}, Value: ""},
		}, extra...),
	}
}
