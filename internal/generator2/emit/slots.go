package emit

import (
	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/gosrc"
)

// slot is the Go expression that fills one slot.
type slot struct {
	expr parser.Expression
	// written reports text that stands in the templ file as it is. A
	// compile error inside it belongs to the templ file.
	written bool
}

// collectSlots returns the Go expressions that fill the slots between the
// static parts of the nodes, in the order of the markup.
//
//	<p id="count">{ c.Count }</p>    c.Count
func collectSlots(nodes []parser.Node) []slot {
	var slots []slot
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.StringExpression:
			slots = append(slots, slot{expr: n.Expression, written: true})
		case *parser.Element:
			for _, a := range n.Attributes {
				if ea, ok := a.(*parser.ExpressionAttribute); ok {
					slots = append(slots, slot{expr: ea.Expression})
				}
			}
			slots = append(slots, collectSlots(n.Children)...)
		}
	}
	return slots
}

// slotCode returns each slot's Go code for the component file. Text that the
// templ file wrote gets markers around it, which become line directives once
// the file is formatted. templ file, and one back to the component file.
//
//	c.Count    /*line page.templ:6:8*/c.Count/*line page_live.go:12:52*/
func slotCode(slots []slot, templPath string) ([]string, error) {
	code := make([]string, len(slots))
	for i, s := range slots {
		if !s.written {
			code[i] = s.expr.Value
			continue
		}
		marked, err := gosrc.Marked(s.expr.Value, templPath, int(s.expr.Range.From.Line)+1, int(s.expr.Range.From.Col)+1)
		if err != nil {
			return nil, err
		}
		code[i] = marked
	}
	return code, nil
}
