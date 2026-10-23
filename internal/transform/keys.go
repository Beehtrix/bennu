// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform

import (
	"fmt"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/a-h/templ/parser/v2/visitor"
	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

// Keys gives every loop of a live template the check of its rows' keys.
func Keys(tf *parser.TemplateFile, pkg gosrc.Package, _ formstruct.Structs) error {
	return named("keys", keys(tf, pkg))
}

// keys rewrites the loops of the file's templates.
func keys(tf *parser.TemplateFile, pkg gosrc.Package) error {
	imports, err := templsrc.Imports(tf)
	if err != nil {
		return err
	}
	var current *templateScope
	v := visitor.New()
	walkTemplate := v.HTMLTemplate
	v.HTMLTemplate = func(n *parser.HTMLTemplate) error {
		current = newTemplateScope(n, imports)
		if err := rewriteLoops(&n.Children, current, nil, pkg); err != nil {
			return err
		}
		return walkTemplate(n)
	}
	walkIf := v.IfExpression
	v.IfExpression = func(n *parser.IfExpression) error {
		for _, nodes := range branchesOf(n) {
			if err := rewriteLoops(nodes, current, nil, pkg); err != nil {
				return err
			}
		}
		return walkIf(n)
	}
	walkSwitch := v.SwitchExpression
	v.SwitchExpression = func(n *parser.SwitchExpression) error {
		for i := range n.Cases {
			if err := rewriteLoops(&n.Cases[i].Children, current, nil, pkg); err != nil {
				return err
			}
		}
		return walkSwitch(n)
	}
	walkElement := v.Element
	v.Element = func(n *parser.Element) error {
		if err := rewriteLoops(&n.Children, current, n, pkg); err != nil {
			return err
		}
		return walkElement(n)
	}
	walkFor := v.ForExpression
	v.ForExpression = func(n *parser.ForExpression) error {
		if err := rewriteLoops(&n.Children, current, nil, pkg); err != nil {
			return err
		}
		return walkFor(n)
	}
	return tf.Visit(v)
}

// branchesOf returns each branch's nodes, with the else last.
func branchesOf(n *parser.IfExpression) []*[]parser.Node {
	branches := []*[]parser.Node{&n.Then}
	for i := range n.ElseIfs {
		branches = append(branches, &n.ElseIfs[i].Then)
	}
	return append(branches, &n.Else)
}

// beforeRowLvs moves the key's insertion point ahead of marked row context declarations.
// The keys transform inserts at the keyed element's index, after the sugar's marked blocks
// that read the key, so without this move the key would be declared after its use.
func beforeRowLvs(nodes []parser.Node, at int) int {
	for at > 0 {
		code, ok := nodes[at-1].(*parser.GoCode)
		if !ok || !strings.HasPrefix(strings.TrimSpace(code.Expression.Value), RowLvMarker) {
			break
		}
		at--
	}
	return at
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
func rewriteLoops(nodes *[]parser.Node, t *templateScope, container *parser.Element, pkg gosrc.Package) error {
	if t.lv == "" {
		return nil
	}
	streamed := isStreamContainer(container)
	if streamed {
		if err := checkStreamContainer(container, *nodes); err != nil {
			return err
		}
	}
	var sets []parser.Node
	for _, n := range *nodes {
		f, ok := n.(*parser.ForExpression)
		if !ok {
			continue
		}
		var keyed *parser.Element
		var key parser.Expression
		if streamed {
			stream, row, id, err := streamRow(f)
			if err != nil {
				return err
			}
			keyed, key = row, id
			sets = append(sets, goCode(StreamMarker+" _ = "+stream, f.Expression.Range))
		} else {
			if streamsOver(t, f, pkg) {
				return fmt.Errorf("for %s: a loop over a stream is the one child of an element with phx-update=\"stream\"", f.Expression.Value)
			}
			var err error
			if keyed, key, err = takeKey(f); err != nil {
				return err
			}
		}
		value := goCode(KeyVar(f)+" := "+key.Value, key.Range)
		check := goCode(fmt.Sprintf("%s if err := %s.Add(%s); err != nil { return err }", DeadRenderOnly, keySet(f), KeyVar(f)), key.Range)
		f.Children = slices.Insert(f.Children, beforeRowLvs(f.Children, slices.Index(f.Children, parser.Node(keyed))), parser.Node(value), parser.Node(check))
		sets = append(sets, goCode(DeadRenderOnly+" "+keySet(f)+" := "+templsrc.LivegenPkgName+".NewKeys()", f.Expression.Range))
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

// StreamMarker opens the block naming the stream the loop after it consumes.
const StreamMarker = "/* stream */"

// StreamExpr reads the stream expression out of a marker block.
func StreamExpr(code string) (string, bool) {
	return strings.CutPrefix(strings.TrimSpace(code), StreamMarker+" _ = ")
}

// isStreamContainer reports whether an element is marked phx-update="stream".
func isStreamContainer(el *parser.Element) bool {
	if el == nil {
		return false
	}
	for _, a := range el.Attributes {
		if c, ok := a.(*parser.ConstantAttribute); ok && c.Key.String() == "phx-update" && c.Value == "stream" {
			return true
		}
	}
	return false
}

// checkStreamContainer requires an id on the container and a loop as its one child.
func checkStreamContainer(el *parser.Element, nodes []parser.Node) error {
	if !hasAttribute(el.Attributes, "id") {
		return fmt.Errorf("<%s phx-update=\"stream\">: the element needs an id", el.Name)
	}
	loops := 0
	for _, n := range nodes {
		switch n.(type) {
		case *parser.ForExpression:
			loops++
		case *parser.Whitespace, *parser.GoComment, *parser.HTMLComment:
		default:
			loops = 2
		}
	}
	if loops != 1 {
		return fmt.Errorf("<%s phx-update=\"stream\">: the element holds one loop over a stream and nothing else", el.Name)
	}
	return nil
}

// streamRow reads a stream loop's stream, row element and the id they share.
func streamRow(f *parser.ForExpression) (string, *parser.Element, parser.Expression, error) {
	header := f.Expression.Value
	loop, err := gosrc.ParseFor(header)
	if err != nil {
		return "", nil, parser.Expression{}, err
	}
	stream, ok := streamOf(loop.Range)
	if !ok {
		return "", nil, parser.Expression{}, fmt.Errorf("for %s: a loop in a stream container ranges over a stream's Items()", header)
	}
	if len(loop.Vars) == 0 || loop.Vars[0] == loop.Value {
		return "", nil, parser.Expression{}, fmt.Errorf("for %s: a stream loop names the row's id first", header)
	}
	idVar := loop.Vars[0]
	row, ok := oneElement(f.Children)
	if !ok {
		return "", nil, parser.Expression{}, fmt.Errorf("for %s: a stream row is one element", header)
	}
	if hasAttribute(row.Attributes, "key") {
		return "", nil, parser.Expression{}, fmt.Errorf("for %s: a stream row is keyed by its id, so drop key", header)
	}
	id, ok := idAttribute(row)
	if !ok || strings.TrimSpace(id.Value) != idVar {
		return "", nil, parser.Expression{}, fmt.Errorf("for %s: a stream row's id is the loop's variable, id={ %s }", header, idVar)
	}
	return stream, row, parser.Expression{Value: idVar, Range: id.Range}, nil
}

// streamOf reads the stream out of a range expression X.Items().
func streamOf(rangeOf string) (string, bool) {
	call, err := gosrc.ParseCall(rangeOf)
	if err != nil || len(call.Args) != 0 || !strings.HasSuffix(call.Fun, ".Items") {
		return "", false
	}
	return strings.TrimSuffix(call.Fun, ".Items"), true
}

// oneElement returns a body's one element, beside code blocks, comments and space.
func oneElement(nodes []parser.Node) (*parser.Element, bool) {
	var el *parser.Element
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.Element:
			if el != nil {
				return nil, false
			}
			el = n
		case *parser.GoCode, *parser.GoComment, *parser.HTMLComment, *parser.Whitespace:
		default:
			return nil, false
		}
	}
	return el, el != nil
}

// idAttribute returns the element's id attribute, when it is an expression.
func idAttribute(el *parser.Element) (parser.Expression, bool) {
	for _, a := range el.Attributes {
		if x, ok := a.(*parser.ExpressionAttribute); ok && x.Key.String() == "id" {
			return x.Expression, true
		}
	}
	return parser.Expression{}, false
}

// streamsOver reports whether the scan shows a loop ranging over a stream field.
func streamsOver(t *templateScope, f *parser.ForExpression, pkg gosrc.Package) bool {
	loop, err := gosrc.ParseFor(f.Expression.Value)
	if err != nil {
		return false
	}
	stream, ok := streamOf(loop.Range)
	if !ok || len(t.params) < 2 {
		return false
	}
	p, err := gosrc.ParsePrimary(stream)
	if err != nil || p.Name != t.params[1].Name {
		return false
	}
	sel, err := gosrc.ParseSelector(stream)
	if err != nil {
		return false
	}
	ref, ok := pkg.TypeAt(t.params[1].Type, append(sel.Path[1:], sel.Sel)...)
	return ok && strings.HasPrefix(ref.Text, "*stream.Stream[")
}

// KeyExpr reads the key expression out of keyVar's value block.
func KeyExpr(code, keyVar string) (string, bool) {
	return strings.CutPrefix(code, keyVar+" := ")
}
