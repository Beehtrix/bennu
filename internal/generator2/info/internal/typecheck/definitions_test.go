package typecheck_test

import (
	"path/filepath"
	"strings"
	"testing"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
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
	if err := defs.Err(); err != nil {
		t.Fatalf("the check reports %v", err)
	}
	var text *parser.StringExpression
	for _, n := range findTemplate(t, trees["page.templ"], "page").Children {
		if el, ok := n.(*parser.Element); ok {
			text = el.Children[0].(*parser.StringExpression)
		}
	}
	checked, ok := defs.LookupExpression(&text.Expression)
	if !ok {
		t.Fatal("the definitions hold no type for a text expression")
	}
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
			if err := decls.Err(); err != nil {
				t.Fatalf("the declarations report %v", err)
			}
			defs, err := decls.ParseDefinitions()
			if err != nil {
				t.Fatal(err)
			}
			got := ""
			if err := defs.Err(); err != nil {
				got = strings.ReplaceAll(err.Error(), dir+string(filepath.Separator), "")
			}
			if got != c.want {
				t.Errorf("got the error\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}

func TestDeclarations_ParseDefinitions_AfterACompileError(t *testing.T) {
	decls, _, _ := runTypeCheck(t, map[string]string{"page.templ": "package main\n\ntempl page(c *Missing) {\n\t<p>Hi</p>\n}\n"})
	if decls.Err() == nil {
		t.Fatal("the declarations report no error for an undefined type")
	}
	if _, err := decls.ParseDefinitions(); err == nil {
		t.Error("the definitions of declarations with a compile error give no error")
	}
}

// handlerPage is a module with a page that holds a text expression and a
// handler, and returns the page's two expressions with the definitions.
func handlerPage(t *testing.T, state, handler string) (defs *typecheck.Definitions, text, attr *parser.Expression) {
	t.Helper()
	const head = "package main\n\nimport \"github.com/bilus/bennu\"\n\n"
	templ := head + "templ page(lv bennu.Ctx, c *Counter) {\n\t<p>{ c.Count }</p>\n\t<button phx-click={ " + handler + " }>+</button>\n}\n"
	decls, _, trees := runTypeCheck(t, map[string]string{"state.go": head + state, "page.templ": templ})
	if err := decls.Err(); err != nil {
		t.Fatalf("the declarations report %v", err)
	}
	defs, err := decls.ParseDefinitions()
	if err != nil {
		t.Fatal(err)
	}
	if err := defs.Err(); err != nil {
		t.Fatalf("the definitions report %v", err)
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

	field, ok := defs.LookupExpression(text)
	if !ok {
		t.Fatal("the definitions hold no text expression")
	}
	if field.Func != nil {
		t.Errorf("a field's expression names the function %s", field.Func.Name)
	}

	method, ok := defs.LookupExpression(attr)
	if !ok {
		t.Fatal("the definitions hold no handler expression")
	}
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

func TestDefinitions_CheckArgument(t *testing.T) {
	const function = "wants[func(bennu.Ctx)]"
	const state = "type Counter struct{ Count int }\n\nfunc (c *Counter) Inc(lv bennu.Ctx) { c.Count++ }\n\nfunc (c *Counter) Get(lv bennu.Ctx) int { return c.Count }\n\nfunc wants[F any](f F) F { return f }\n"
	cases := []struct {
		name    string
		handler string
		want    string // the error with each path relative to the module, or "" for none
	}{
		{name: "an argument of the function's type", handler: "c.Inc"},
		{name: "a field of another type", handler: "c.Count", want: "page.templ:7:22: cannot use c.Count (variable of type int) as func(bennu.Ctx) value in argument to wants[func(bennu.Ctx)]"},
		{name: "a method with another result", handler: "c.Get", want: "page.templ:7:22: cannot use c.Get (value of type func(lv bennu.Ctx) int) as func(bennu.Ctx) value in argument to wants[func(bennu.Ctx)]"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			defs, _, attr := handlerPage(t, state, c.handler)
			written := attr.Value
			attr.Value = "changed"
			got := ""
			checked, err := defs.CheckArgument(attr, function)
			if !checked {
				t.Fatal("the definitions hold no body for the handler")
			}
			if err != nil {
				got = err.Error()
				got = got[strings.LastIndex(got, "page.templ"):]
			}
			if got != c.want {
				t.Errorf("for %s got the error\n%s\nwant\n%s", written, got, c.want)
			}
		})
	}
}

func TestDefinitions_CheckArgument_UnknownExpression(t *testing.T) {
	defs, _, _ := handlerPage(t, "type Counter struct{ Count int }\n\nfunc (c *Counter) Inc(lv bennu.Ctx) { c.Count++ }\n", "c.Inc")
	if checked, err := defs.CheckArgument(&parser.Expression{Value: "c.Inc"}, "wants"); checked || err != nil {
		t.Errorf("for an expression of no checked body got checked %v and the error %v, want false and none", checked, err)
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
			checked, ok := defs.LookupExpression(attr)
			if !ok {
				t.Fatal("the definitions hold no handler expression")
			}
			if checked.Type.Fragment != c.want {
				t.Errorf("got the type %s, want %s", checked.Type.Fragment, c.want)
			}
		})
	}
}
