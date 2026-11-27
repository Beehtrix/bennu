package info_test

import (
	"fmt"
	"testing"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info"
)

// describeAttribute returns the attribute's variant, with type-dependent info,
// examples:
//
//	info.HandlerAttribute Open
//	info.ValueAttribute string
//	info.ClassAttribute
func describeAttribute(a info.Attribute) string {
	variant := fmt.Sprintf("%T", a)
	switch a := a.(type) {
	case info.HandlerAttribute:
		return variant + " " + a.Handler().Method()
	case info.ValueAttribute:
		return variant + " " + a.Expression().Type().String()
	case info.URLAttribute:
		return variant + " " + a.Expression().Type().String()
	}
	return variant
}

func TestPackage_LookupAttribute(t *testing.T) {
	const (
		head  = "package page\n\nimport \"github.com/bilus/bennu\"\n\n"
		state = `package page

import (
	"github.com/a-h/templ"
	"github.com/bilus/bennu"
)

type Card struct {
	Title  string
	Link   string
	ID     int
	Style  string
	Script templ.ComponentScript
}

func (c *Card) Open(lv bennu.Ctx) {}
`
		live  = "lv bennu.Ctx, c *Card"
		plain = "c *Card"
	)
	cases := []struct {
		name    string
		params  string
		element string
		want    string
	}{
		{name: "a method of the state on a phx- attribute", params: live, element: `<button phx-click={ c.Open }>+</button>`, want: "info.HandlerAttribute Open"},
		{name: "a field of the state on a phx-value attribute", params: live, element: `<button phx-value-id={ c.ID }>+</button>`, want: "info.ValueAttribute int"},
		{name: "a constant on a phx-value attribute", params: live, element: `<button phx-value-id={ "7" }>+</button>`, want: "info.ValueAttribute string"},
		{name: "a method of the state on a phx-value attribute", params: live, element: `<button phx-value-id={ c.Open }>+</button>`, want: "info.ValueAttribute func(lv github.com/bilus/bennu.Ctx)"},
		{name: "a method of the state on a phx-window- attribute", params: live, element: `<div phx-window-keydown={ c.Open }>x</div>`, want: "info.HandlerAttribute Open"},
		{name: "a method of the state on phx-auto-recover", params: live, element: `<form phx-auto-recover={ c.Open }></form>`, want: "info.HandlerAttribute Open"},
		{name: "a field of the state on phx-target", params: live, element: `<button phx-target={ c.Title }>+</button>`, want: "info.ValueAttribute string"},
		{name: "a field of the state on phx-debounce", params: live, element: `<input phx-debounce={ c.ID }/>`, want: "info.ValueAttribute int"},
		{name: "a phx- attribute of a plain template", params: plain, element: `<button phx-click={ c.Open }>+</button>`, want: "info.ValueAttribute func(lv github.com/bilus/bennu.Ctx)"},
		{name: "a title", params: live, element: `<p title={ c.Title }>x</p>`, want: "info.ValueAttribute string"},
		{name: "href on a", params: live, element: `<a href={ c.Link }>x</a>`, want: "info.URLAttribute string"},
		{name: "href on link", params: live, element: `<link href={ c.Link }/>`, want: "info.URLAttribute string"},
		{name: "action on form", params: live, element: `<form action={ c.Link }></form>`, want: "info.URLAttribute string"},
		{name: "data on object", params: live, element: `<object data={ c.Link }></object>`, want: "info.URLAttribute string"},
		{name: "href on another element", params: live, element: `<p href={ c.Link }>x</p>`, want: "info.ValueAttribute string"},
		{name: "src on img", params: live, element: `<img src={ c.Link }/>`, want: "info.ValueAttribute string"},
		{name: "a URL attribute of a plain template", params: plain, element: `<a href={ c.Link }>x</a>`, want: "info.URLAttribute string"},
		{name: "a class", params: live, element: `<p class={ "card", c.Title }>x</p>`, want: "info.ClassAttribute"},
		{name: "a style", params: live, element: `<p style={ c.Style }>x</p>`, want: "info.StyleAttribute"},
		{name: "a script on an on attribute", params: live, element: `<button onclick={ c.Script }>+</button>`, want: "info.ScriptAttribute"},
		{name: "a script on an hx-on: attribute", params: live, element: `<button hx-on:click={ c.Script }>+</button>`, want: "info.ScriptAttribute"},
		{name: "an attribute on an element below another", params: live, element: `<div><a href={ c.Link }>x</a></div>`, want: "info.URLAttribute string"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := firstPackage(t, map[string]string{
				"state.go":   state,
				"page.templ": head + "templ page(" + c.params + ") {\n\t" + c.element + "\n}\n",
			})
			attr := firstExpressionAttribute(firstTemplate(t, p).Children)
			if attr == nil {
				t.Fatal("the template has no attribute with an expression")
			}
			got, ok := p.LookupAttribute(attr)
			if !ok {
				t.Fatal("the package does not know the attribute")
			}
			if describeAttribute(got) != c.want {
				t.Errorf("got %s, want %s", describeAttribute(got), c.want)
			}
			attr.Expression.Value = "changed"
			if again, ok := p.LookupAttribute(attr); !ok || describeAttribute(again) != c.want {
				t.Errorf("after a change of the attribute's text got %v, %s; want the same attribute", ok, describeAttribute(again))
			}
		})
	}
}

func TestPackage_LookupAttribute_Unknown(t *testing.T) {
	p := firstPackage(t, hello)
	if got, ok := p.LookupAttribute(&parser.ExpressionAttribute{}); ok || got != nil {
		t.Errorf("got %v, %v for an attribute of no loaded file; want nil, false", got, ok)
	}
	var zero info.Package
	if got, ok := zero.LookupAttribute(&parser.ExpressionAttribute{}); ok || got != nil {
		t.Errorf("got %v, %v from a zero Package; want nil, false", got, ok)
	}
}

func TestAttribute_Zero(t *testing.T) {
	if h := (info.HandlerAttribute{}).Handler(); h.Method() != "" {
		t.Errorf("a zero HandlerAttribute has the method %q, want none", h.Method())
	}
	expressions := map[string]info.Expression{
		"ValueAttribute": info.ValueAttribute{}.Expression(),
		"URLAttribute":   info.URLAttribute{}.Expression(),
	}
	for name, e := range expressions {
		if e.Type() == nil || e.Type().String() != "" || len(e.Imports()) != 0 {
			t.Errorf("a zero %s has the type %v and the imports %v, want a zero expression", name, e.Type(), e.Imports())
		}
	}
}
