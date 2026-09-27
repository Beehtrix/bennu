// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform

import (
	"fmt"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/a-h/templ/parser/v2/visitor"
	"github.com/bilus/live-templ/gosrc"
)

// Keys gives every loop of a live template the check of its rows' keys.
func Keys() Transform {
	return newTransform("keys", func(tf *parser.TemplateFile, _ gosrc.Package) error {
		live := false
		v := visitor.New()
		walkTemplate := v.HTMLTemplate
		v.HTMLTemplate = func(n *parser.HTMLTemplate) error {
			live = walkedTemplate(n).lv != ""
			if err := rewriteLoops(&n.Children, live); err != nil {
				return err
			}
			return walkTemplate(n)
		}
		walkElement := v.Element
		v.Element = func(n *parser.Element) error {
			if err := rewriteLoops(&n.Children, live); err != nil {
				return err
			}
			return walkElement(n)
		}
		walkFor := v.ForExpression
		v.ForExpression = func(n *parser.ForExpression) error {
			if err := rewriteLoops(&n.Children, live); err != nil {
				return err
			}
			return walkFor(n)
		}
		return tf.Visit(v)
	})
}

// DeadRenderOnly opens a code block the tree render skips.
const DeadRenderOnly = "/* dead render only */"

// KeyVar names the variable holding a row's key, after the loop's position.
func KeyVar(f *parser.ForExpression) string {
	return fmt.Sprintf("_key%d_%d", f.Expression.Range.From.Line, f.Expression.Range.From.Col)
}

// keySet names a loop's set of keys, after the loop's position.
func keySet(f *parser.ForExpression) string {
	return fmt.Sprintf("_keys%d_%d", f.Expression.Range.From.Line, f.Expression.Range.From.Col)
}

// rewriteLoops rewrites the loops among the nodes of a live template.
func rewriteLoops(nodes *[]parser.Node, live bool) error {
	if !live {
		return nil
	}
	var sets []parser.Node
	for _, n := range *nodes {
		f, ok := n.(*parser.ForExpression)
		if !ok {
			continue
		}
		keyed, key, err := takeKey(f)
		if err != nil {
			return err
		}
		value := goCode(KeyVar(f)+" := "+key.Value, key.Range)
		check := goCode(fmt.Sprintf("%s if err := %s.Add(%s); err != nil { return err }", DeadRenderOnly, keySet(f), KeyVar(f)), key.Range)
		f.Children = slices.Insert(f.Children, slices.Index(f.Children, parser.Node(keyed)), parser.Node(value), parser.Node(check))
		sets = append(sets, goCode(DeadRenderOnly+" "+keySet(f)+" := live.NewKeys()", f.Expression.Range))
	}
	if len(sets) == 0 {
		return nil
	}
	lead := 0
	for lead < len(*nodes) {
		if _, ok := (*nodes)[lead].(*parser.Whitespace); !ok {
			break
		}
		lead++
	}
	*nodes = slices.Concat((*nodes)[:lead], sets, (*nodes)[lead:])
	return nil
}

// takeKey returns a loop body's keyed element and key, and takes the attribute out.
func takeKey(f *parser.ForExpression) (*parser.Element, parser.Expression, error) {
	header := f.Expression.Value
	var keyed *parser.Element
	var keys []parser.Expression
	for _, n := range f.Children {
		el, ok := n.(*parser.Element)
		if !ok {
			continue
		}
		var at []int
		for i, a := range el.Attributes {
			switch a := a.(type) {
			case *parser.ConstantAttribute:
				if a.Key.String() == "key" {
					return nil, parser.Expression{}, fmt.Errorf("for %s: the key %q is the same for every row, so write key={ expr }", header, a.Value)
				}
			case *parser.ExpressionAttribute:
				if a.Key.String() == "key" {
					keyed = el
					keys = append(keys, a.Expression)
					at = append(at, i)
				}
			}
		}
		for j := len(at) - 1; j >= 0; j-- {
			el.Attributes = slices.Delete(el.Attributes, at[j], at[j]+1)
		}
	}
	switch len(keys) {
	case 0:
		return nil, parser.Expression{}, fmt.Errorf("for %s: a loop needs key={ expr } on one of its top-level elements", header)
	case 1:
		return keyed, keys[0], nil
	}
	return nil, parser.Expression{}, fmt.Errorf("for %s: two elements have a key, and a row has one", header)
}

// goCode returns a code node with the text, on a line of its own.
func goCode(text string, at parser.Range) *parser.GoCode {
	return &parser.GoCode{Expression: parser.Expression{Value: text, Range: at}, TrailingSpace: parser.SpaceVertical}
}

// KeyExpr reads the key expression out of keyVar's value block.
func KeyExpr(code, keyVar string) (string, bool) {
	return strings.CutPrefix(code, keyVar+" := ")
}
