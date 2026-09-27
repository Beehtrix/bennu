// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"
	"slices"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/a-h/templ/parser/v2/visitor"
)

// keySet names the set of keys of a loop, after the loop's position.
func keySet(f *parser.ForExpression) string {
	return fmt.Sprintf("_keys%d_%d", f.Expression.Range.From.Line, f.Expression.Range.From.Col)
}

// insertKeyChecks declares each keyed loop's set of keys, for templ's render.
func insertKeyChecks(tf *parser.TemplateFile, keys map[*parser.ForExpression]bool) error {
	withSets := func(nodes []parser.Node) []parser.Node {
		var sets []parser.Node
		for _, node := range nodes {
			if f, ok := node.(*parser.ForExpression); ok && keys[f] {
				sets = append(sets, goCode(keySet(f)+" := live.NewKeys()", f.Expression.Range))
			}
		}
		if len(sets) == 0 {
			return nodes
		}
		lead := 0
		for lead < len(nodes) {
			if _, ok := nodes[lead].(*parser.Whitespace); !ok {
				break
			}
			lead++
		}
		return slices.Concat(nodes[:lead], sets, nodes[lead:])
	}
	v := visitor.New()
	walkTemplate := v.HTMLTemplate
	v.HTMLTemplate = func(t *parser.HTMLTemplate) error {
		t.Children = withSets(t.Children)
		return walkTemplate(t)
	}
	walkElement := v.Element
	v.Element = func(e *parser.Element) error {
		e.Children = withSets(e.Children)
		return walkElement(e)
	}
	walkFor := v.ForExpression
	v.ForExpression = func(f *parser.ForExpression) error {
		f.Children = withSets(f.Children)
		return walkFor(f)
	}
	return tf.Visit(v)
}

// goCode returns a Go code node with the text, at the range.
func goCode(text string, at parser.Range) *parser.GoCode {
	return &parser.GoCode{Expression: parser.Expression{Value: text, Range: at}}
}
