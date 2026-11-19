package emit

import parser "github.com/a-h/templ/parser/v2"

// collectSlots returns the Go expressions that fill the slots between the
// static parts of the nodes, in the order of the markup.
//
//	<p id="count">{ c.Count }</p>    c.Count
func collectSlots(nodes []parser.Node) []string {
	var slots []string
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.StringExpression:
			slots = append(slots, n.Expression.Value)
		case *parser.Element:
			for _, a := range n.Attributes {
				if ea, ok := a.(*parser.ExpressionAttribute); ok {
					slots = append(slots, ea.Expression.Value)
				}
			}
			slots = append(slots, collectSlots(n.Children)...)
		}
	}
	return slots
}
