package typecheck_test

import (
	"testing"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
	"github.com/bilus/bennu/internal/generator2/internal/generr"
)

func TestDefinitions_LookupExpression(t *testing.T) {
	decls, _, trees := runTypeCheck(t, map[string]string{
		"state.go":   "package main\n\ntype Counter struct{ Count int }\n",
		"page.templ": "package main\n\ntempl page(c *Counter) {\n\t<p>{ c.Count }</p>\n}\n",
	})
	defs, err := decls.ParseDefinitions()
	if err != nil {
		t.Fatal(err)
	}
	var text *parser.StringExpression
	for _, n := range findTemplate(t, trees["page.templ"], "page").Children {
		if el, ok := n.(*parser.Element); ok {
			text = el.Children[0].(*parser.StringExpression)
		}
	}
	checked := lookupExpression(t, defs, &text.Expression)
	if checked.Type.Fragment != "int" {
		t.Errorf("got the type %s, want int", checked.Type.Fragment)
	}
}

func TestDefinitions_Err(t *testing.T) {
	const state = "package main\n\ntype Counter struct{ Count int }\n"
	cases := []struct {
		name  string
		templ string // page.templ after its package clause
		want  string // the error with each path relative to the module
	}{
		{
			name:  "an undefined field",
			templ: "templ page(c *Counter) {\n\t<p>{ c.Missing }</p>\n}\n",
			want:  "page.templ:4:9: c.Missing undefined (type *Counter has no field or method Missing)",
		},
		{
			name:  "two mistakes keep the order of the file",
			templ: "templ page(c *Counter) {\n\t<p>{ c.Missing }</p>\n\t<p>{ other }</p>\n}\n",
			want:  "page.templ:4:9: c.Missing undefined (type *Counter has no field or method Missing)\npage.templ:5:7: undefined: other",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			decls, dir, _ := runTypeCheck(t, map[string]string{"state.go": state, "page.templ": "package main\n\n" + c.templ})
			_, err := decls.ParseDefinitions()
			got := ""
			if err != nil {
				got = generr.RelativePaths(dir, err).Error()
			}
			if got != c.want {
				t.Errorf("got the error\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}

// handlerPage is a module with a page that holds a text expression and a
// handler, and returns the page's two expressions with the definitions.
func handlerPage(t *testing.T, state, handler string) (defs *typecheck.Definitions, text, attr *parser.Expression) {
	t.Helper()
	const head = "package main\n\nimport \"github.com/bilus/bennu\"\n\n"
	templ := head + "templ page(lv bennu.Ctx, c *Counter) {\n\t<p>{ c.Count }</p>\n\t<button phx-click={ " + handler + " }>+</button>\n}\n"
	decls, _, trees := runTypeCheck(t, map[string]string{"state.go": head + state, "page.templ": templ})
	defs, err := decls.ParseDefinitions()
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range findTemplate(t, trees["page.templ"], "page").Children {
		el, ok := n.(*parser.Element)
		if !ok {
			continue
		}
		if el.Name == "p" {
			text = &el.Children[0].(*parser.StringExpression).Expression
		} else {
			attr = &el.Attributes[0].(*parser.ExpressionAttribute).Expression
		}
	}
	return defs, text, attr
}

func TestDefinitions_LookupExpression_Func(t *testing.T) {
	defs, text, attr := handlerPage(t, "type Counter struct{ Count int }\n\nfunc (c *Counter) Inc(lv bennu.Ctx) { c.Count++ }\n", "c.Inc")

	field := lookupExpression(t, defs, text)
	if field.Func != nil {
		t.Errorf("a field's expression names the function %s", field.Func.Name)
	}

	method := lookupExpression(t, defs, attr)
	decl := method.Func
	if decl == nil {
		t.Fatal("a method's expression names no function")
	}
	if decl.IsTempl {
		t.Error("the declaration of a method is marked as a template")
	}
	if decl.Name != "Inc" || decl.Receiver == nil || decl.Receiver.Type.Fragment != "*Counter" || len(decl.Params) != 1 || decl.Params[0].Type.Fragment != "bennu.Ctx" {
		t.Errorf("got the declaration %+v, want Inc of *Counter with one parameter bennu.Ctx", *decl)
	}
}

func TestDefinitions_LookupExpression_HandlerCall(t *testing.T) {
	const state = "type Counter struct{ Count int }\n\nfunc (c *Counter) Add(lv bennu.Ctx, n int) { c.Count += n }\n\nfunc (c *Counter) Name() string { return \"inc\" }\n"
	cases := []struct {
		name    string
		handler string
		want    string // the type as Go writes it
	}{
		{name: "a call without a value", handler: "c.Add(lv, 5)", want: "()"},
		{name: "a call with a value", handler: "c.Name()", want: "string"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			defs, _, attr := handlerPage(t, state, c.handler)
			checked := lookupExpression(t, defs, attr)
			if checked.Type.Fragment != c.want {
				t.Errorf("got the type %s, want %s", checked.Type.Fragment, c.want)
			}
		})
	}
}
