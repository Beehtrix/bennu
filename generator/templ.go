// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"
	"path"
	"reflect"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/live-templ/gosrc"
	"github.com/bilus/live-templ/live"
)

type liveTempl struct {
	name    string
	params  string
	statics []string
	slots   []string
	sources []sourceElement
}

func parseLiveTemplate(t *parser.HTMLTemplate) (templ liveTempl, err error) {
	var ok bool
	templ.name, templ.params, ok = strings.Cut(t.Expression.Value, "(")
	if !ok {
		return templ, fmt.Errorf("template %q: no parameter list", t.Expression.Value)
	}
	templ.params = strings.TrimSuffix(templ.params, ")")
	if !leadsWithCtx(templ.params) {
		return templ, fmt.Errorf("template %s: the first parameter must be live.Ctx", templ.name)
	}
	var m markupParser
	if err := m.parse(t.Children, nil); err != nil {
		return templ, fmt.Errorf("template %s: %w", templ.name, err)
	}
	templ.statics, templ.slots, templ.sources = m.done()

	return templ, nil
}

// ctxType is live.Ctx.
var ctxType = gosrc.TypeRef{
	Text: fmt.Sprintf("%s.%s", livePkgName, ctxTypeName),
	Pkg:  livePkgName,
	Name: ctxTypeName,
}

var (
	livePkgName = path.Base(reflect.TypeOf(live.App{}).PkgPath())
	ctxTypeName = reflect.TypeOf(live.Ctx{}).Name()
)

// leadsWithCtx reports whether a parameter list starts with a live.Ctx,
// which every template's must: the tree rendering function takes the
// template's parameters as its own, and the first is the live page's Ctx.
func leadsWithCtx(params string) bool {
	list, err := gosrc.ParseParams(params)
	return err == nil && len(list) > 0 && list[0].Type == ctxType
}

// markupParser parses template markup to collect its statics, the Go
// expressions between them, and the source elements: the elements with
// live.On calls, each with its handlers and its phx-value attributes. Writing to it appends
// to the static under construction; opening a slot closes that static and
// starts the next.
type markupParser struct {
	statics []string
	slots   []string
	sources []sourceElement
	cur     strings.Builder
}

func (mp *markupParser) write(s string) { mp.cur.WriteString(s) }

func (mp *markupParser) slot(expr string) {
	mp.statics = append(mp.statics, mp.cur.String())
	mp.cur.Reset()
	mp.slots = append(mp.slots, expr)
}

// done closes the last static. A template with n slots has n+1 statics,
// which is what tree.New counts on.
func (mp *markupParser) done() ([]string, []string, []sourceElement) {
	return append(mp.statics, mp.cur.String()), mp.slots, mp.sources
}

// parse appends the markup of nodes to m, and refuses a node it does not
// know how to write.
func (mp *markupParser) parse(nodes []parser.Node, next parser.Node) error {
	for i, n := range nodes {
		after := next
		if i+1 < len(nodes) {
			after = nodes[i+1]
		}
		switch n := n.(type) {
		case *parser.Element:
			mp.write("<" + n.Name)
			el, err := writeAttrs(mp, n)
			if err != nil {
				return err
			}
			if len(el.targets) > 0 {
				mp.sources = append(mp.sources, el)
			}
			mp.write(">")
			if n.IsVoidElement() {
				break // void elements have no closing tag, and templ writes none
			}
			if err := mp.parse(n.Children, nil); err != nil {
				return err
			}
			mp.write("</" + n.Name + ">")
		case *parser.Text:
			mp.write(n.Value)
		case *parser.StringExpression:
			mp.slot(n.Expression.Value)
		case *parser.Whitespace:
			continue
		default:
			return fmt.Errorf("%T is not supported yet", n)
		}
		mp.writeTrailingSpace(n, after)
	}
	return nil
}

// writeTrailingSpace writes the one space templ writes here, which it does
// only between two nodes that both render inline.
func (mp *markupParser) writeTrailingSpace(n, after parser.Node) {
	if !inlineOrText(n) || !inlineOrText(after) {
		return
	}
	if w, ok := n.(parser.WhitespaceTrailer); ok && w.Trailing() != parser.SpaceNone {
		mp.write(" ")
	}
}

// inlineOrText reports whether a node renders without whitespace around it,
// which is templ's test for whether the space between two nodes survives.
func inlineOrText(n parser.Node) bool {
	switch n := n.(type) {
	case *parser.Element:
		return !n.IsBlockElement()
	case *parser.Text, *parser.StringExpression:
		return true
	}
	return false
}
