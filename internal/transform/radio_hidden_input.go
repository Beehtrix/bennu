// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform

import (
	"slices"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/a-h/templ/parser/v2/visitor"
	"github.com/bilus/bennu/internal/gosrc"
)

// RadioHiddenInput puts a hidden empty input for each radio name at the start of its form.
func RadioHiddenInput() Transform {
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

// withRadioInputs is a form's nodes, led by a hidden empty input for each radio name lacking one.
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
	var lead []parser.Node
	for _, name := range names {
		if !hidden[name] {
			lead = append(lead, emptyInput(name))
		}
	}
	return append(lead, nodes...)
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

// emptyInput returns a hidden input that sends an empty value under the name.
func emptyInput(name string) *parser.Element {
	return &parser.Element{
		Name: "input",
		Attributes: []parser.Attribute{
			&parser.ConstantAttribute{Key: parser.ConstantAttributeKey{Name: "type"}, Value: "hidden"},
			&parser.ConstantAttribute{Key: parser.ConstantAttributeKey{Name: "name"}, Value: name},
			&parser.ConstantAttribute{Key: parser.ConstantAttributeKey{Name: "value"}, Value: ""},
		},
	}
}
