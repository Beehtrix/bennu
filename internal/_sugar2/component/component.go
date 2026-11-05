// Package component finds and rewrites live component calls in a template.
package component

import (
	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/_sugar2/scope"
)

// Component holds a live component call and the scope around it.
type Component struct {
	node  *parser.TemplElementExpression
	Scope *scope.Scope
}

// Parse is a placeholder: it returns false for every call.
func Parse(n *parser.TemplElementExpression, sc *scope.Scope) (Component, bool, error) {
	return Component{}, false, nil
}

// Desugar is a placeholder: it leaves the call as written.
func (c Component) Desugar() {
}
