package emit

import (
	"strings"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info"
	"github.com/bilus/bennu/internal/generator2/internal/generr"
	"github.com/bilus/bennu/internal/gosrc"
)

// slot fills one slot of a tree. It writes the statements that set slot i
// of the tree variable, with the templ file's own text between line
// markers.
type slot interface {
	emitSet(w *codeEmitter, tree string, i int) error
}

// valueSlot is a dynamic value between static text, example:
//
//	{ c.Count }
//
// in
//
//	<p id="count">{ c.Count }</p>
type valueSlot struct {
	expr *parser.Expression
	info info.Expression
}

// urlSlot is the value of one of templ's URL attributes, example:
//
//	<a href={ c.Link }>
type urlSlot struct {
	expr *parser.Expression
	info info.Expression
}

// handlerSlot is a handler attribute's value after the rewrite, example:
//
//	livegen.On(lv, "Inc", livegen.Method[func(bennu.Ctx)](c.Inc))
type handlerSlot struct {
	expr *parser.Expression
}

// liveTemplateCallSlot is a call of a live template's tree function, with optional
// arguments, example:
//
//	@cellPanel(lv, &b.Left)    cellPanelTree, with the arguments lv, &b.Left
type liveTemplateCallSlot struct {
	node *parser.TemplElementExpression
	call info.TemplateCall
}

// collectSlots returns the slots between the static parts of the nodes, in
// the order it appears.
func collectSlots(p *info.Package, nodes []parser.Node) ([]slot, error) {
	var slots []slot
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.StringExpression:
			slots = append(slots, newValueSlot(p, &n.Expression))
		case *parser.TemplElementExpression:
			s, err := newLiveTemplateCallSlot(p, n)
			if err != nil {
				return nil, err
			}
			slots = append(slots, s)
		case *parser.Element:
			for _, a := range n.Attributes {
				ea, ok := a.(*parser.ExpressionAttribute)
				if !ok {
					continue
				}
				s, err := newAttributeSlot(p, ea)
				if err != nil {
					return nil, err
				}
				slots = append(slots, s)
			}
			below, err := collectSlots(p, n.Children)
			if err != nil {
				return nil, err
			}
			slots = append(slots, below...)
		}
	}
	return slots, nil
}

// newValueSlot creates the slot for a dynamic expression.
func newValueSlot(p *info.Package, e *parser.Expression) valueSlot {
	checked, _ := p.LookupExpression(e)
	return valueSlot{expr: e, info: checked}
}

// newAttributeSlot creates the slot for an attribute's expression. It
// returns an error for an attribute that the emitter does not support.
func newAttributeSlot(p *info.Package, a *parser.ExpressionAttribute) (slot, error) {
	found, _ := p.LookupAttribute(a)
	switch found := found.(type) {
	case info.HandlerAttribute:
		return handlerSlot{expr: &a.Expression}, nil
	case info.ValueAttribute:
		return valueSlot{expr: &a.Expression, info: found.Expression()}, nil
	case info.URLAttribute:
		return urlSlot{expr: &a.Expression, info: found.Expression()}, nil
	}
	// TODO(bilus): Add support for an expression in class, style and script
	// attributes.
	return nil, generr.NewSyntaxError(a.Expression.Range.From, "the attribute %s with an expression is not supported", a.Key.String())
}

// newLiveTemplateCallSlot creates the slot for a live template call. It returns
// an error if the passed expression calls a plain template or is not a template
// call.
func newLiveTemplateCallSlot(p *info.Package, n *parser.TemplElementExpression) (liveTemplateCallSlot, error) {
	at := n.Expression.Range.From
	call, ok := p.LookupTemplateCall(n)
	// TODO(bilus): Add support for calls of plain templates, of methods and
	// of templates of other packages.
	if !ok || !call.Callee().IsLive() {
		return liveTemplateCallSlot{}, generr.NewSyntaxError(at, "the call %s is not supported", n.Expression.Value)
	}
	// TODO(bilus): Add support for calls with children.
	if len(n.Children) > 0 {
		return liveTemplateCallSlot{}, generr.NewSyntaxError(at, "a call with children is not supported")
	}
	return liveTemplateCallSlot{node: n, call: call}, nil
}

// args returns the call's arguments, at their own place in the templ file.
//
//	cellPanel(lv, &b.Left)    lv, &b.Left
func (s liveTemplateCallSlot) args() (parser.Expression, error) {
	e := s.node.Expression
	open := s.call.Callee().Decl().Name() + "("
	args, hasOpen := strings.CutPrefix(e.Value, open)
	args, hasClose := strings.CutSuffix(args, ")")
	if !hasOpen || !hasClose {
		return parser.Expression{}, generr.NewSyntaxError(e.Range.From, "internal error: the call %s does not start with %s", e.Value, open)
	}
	from := e.Range.From
	from.Col += uint32(len(open)) //nolint:gosec // open is the short text before the call's arguments.
	return parser.Expression{Value: args, Range: parser.Range{From: from, To: e.Range.To}}, nil
}

// call returns a function that writes the call of fn on an argument. The
// compiler reports a value that breaks fn's constraint at the call's
// parenthesis, so the parenthesis has the expression's place in the templ
// file.
//
//	call("livegen.Text", "page.templ", at)("c.Count")    livegen.Text/*line page.templ:6:8*/(/*line page_live.go:12:52*/c.Count)
func call(fn, templPath string, at parser.Range) func(arg string) string {
	return func(arg string) string {
		return fn + marked("(", templPath, at) + arg + ")"
	}
}

// marked returns a fragment of Go code between two markers, which become line
// directives once the file is formatted. The opening makes it so a compile
// error anywhere inside it points to the templ file, at the range's start; the
// closing marker reverts to the default behavior of compile errors pointing to
// the generated .go file.
//
// Note: A column counts from the fragment's start so make sure to insert markers
// right before the original text so errors point to the right column in its
// template.
//
//	c.Count    /*line page.templ:6:8*/c.Count/*line page_live.go:12:52*/
func marked(fragment string, templPath string, at parser.Range) string {
	return gosrc.Marked(fragment, templPath, int(at.From.Line)+1, int(at.From.Col)+1)
}

// treeFuncName returns the name of a live template's tree function.
func treeFuncName(template string) string {
	return template + "Tree"
}
