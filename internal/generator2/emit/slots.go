package emit

import (
	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/gosrc"
)

// collectSlots returns the Go expressions that fill the slots between the
// static parts of the nodes, in the order of the markup.
//
//	<p id="count">{ c.Count }</p>    c.Count
func collectSlots(nodes []parser.Node) []parser.Expression {
	var slots []parser.Expression
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.StringExpression:
			slots = append(slots, n.Expression)
		case *parser.Element:
			for _, a := range n.Attributes {
				if ea, ok := a.(*parser.ExpressionAttribute); ok {
					slots = append(slots, ea.Expression)
				}
			}
			slots = append(slots, collectSlots(n.Children)...)
		}
	}
	return slots
}

// slotCode returns each slot's Go code for the component file: the
// expression between two markers, which become line directives once the
// file is formatted. The first gives the expression its place in the templ
// file, so a compile error anywhere inside it names the templ file and the
// expression's line; the second returns to the component file.
//
// A column counts from the expression's start. For text that a rewrite put
// before the templ file's own, it lies that much further right.
//
//	c.Count    /*line page.templ:6:8*/c.Count/*line page_live.go:12:52*/
func slotCode(slots []parser.Expression, templPath string) ([]string, error) {
	code := make([]string, len(slots))
	for i, s := range slots {
		marked, err := gosrc.Marked(s.Value, templPath, int(s.Range.From.Line)+1, int(s.Range.From.Col)+1)
		if err != nil {
			return nil, err
		}
		code[i] = marked
	}
	return code, nil
}
