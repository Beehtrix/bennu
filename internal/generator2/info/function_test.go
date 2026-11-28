package info_test

import (
	"slices"
	"testing"
)

func TestFunctionDecl(t *testing.T) {
	const (
		bennu = "import \"github.com/bilus/bennu\"\n\n"
		body  = " {\n\t<h1>Hi</h1>\n}\n"
	)
	cases := []struct {
		name     string
		templ    string // page.templ after its package clause
		state    string // state.go after its package clause, when not empty
		tmpl     string
		receiver string
		params   []string // each parameter as Go writes it
		list     string
	}{
		{
			name:     "no parameter",
			templ:    "templ hello()" + body,
			tmpl:     "hello",
			state:    "",
			receiver: "",
			params:   nil,
			list:     "",
		},
		{
			name:     "named parameters",
			templ:    bennu + "templ page(lv bennu.Ctx, c *Counter)" + body,
			state:    "type Counter struct{ N int }\n",
			tmpl:     "page",
			params:   []string{"lv bennu.Ctx", "c *Counter"},
			list:     "lv bennu.Ctx, c *Counter",
			receiver: "",
		},
		{
			name:     "two names with one type",
			templ:    "templ hello(a, b string)" + body,
			tmpl:     "hello",
			params:   []string{"a string", "b string"},
			list:     "a string, b string",
			state:    "",
			receiver: "",
		},
		{
			name:     "a variadic parameter",
			templ:    "templ hello(names ...string)" + body,
			tmpl:     "hello",
			params:   []string{"names ...string"},
			list:     "names ...string",
			state:    "",
			receiver: "",
		},
		{
			name:     "a function",
			templ:    "templ hello(f func(int) (string, error))" + body,
			tmpl:     "hello",
			params:   []string{"f func(int) (string, error)"},
			list:     "f func(int) (string, error)",
			state:    "",
			receiver: "",
		},
		{
			name:     "an array with a constant length",
			templ:    "templ hello(xs [size]int)" + body,
			state:    "const size = 3\n",
			tmpl:     "hello",
			params:   []string{"xs [size]int"},
			list:     "xs [size]int",
			receiver: "",
		},
		{
			name:     "a map and a channel",
			templ:    "templ hello(m map[string][]int, ch <-chan int)" + body,
			tmpl:     "hello",
			params:   []string{"m map[string][]int", "ch <-chan int"},
			list:     "m map[string][]int, ch <-chan int",
			state:    "",
			receiver: "",
		},
		{
			name:     "a struct type and an interface type",
			templ:    "templ hello(s struct{ A int }, i interface{ String() string })" + body,
			tmpl:     "hello",
			params:   []string{"s struct{ A int }", "i interface{ String() string }"},
			list:     "s struct{ A int }, i interface{ String() string }",
			state:    "",
			receiver: "",
		},
		{
			name:     "an instance of a generic type",
			templ:    "templ hello(b Box[int])" + body,
			state:    "type Box[T any] struct{ V T }\n",
			tmpl:     "hello",
			params:   []string{"b Box[int]"},
			list:     "b Box[int]",
			receiver: "",
		},
		{
			name:     "a blank parameter",
			templ:    "templ hello(_ int)" + body,
			tmpl:     "hello",
			params:   []string{"_ int"},
			list:     "_ int",
			state:    "",
			receiver: "",
		},
		{
			name:     "an unnamed parameter",
			templ:    bennu + "templ page(bennu.Ctx)" + body,
			tmpl:     "page",
			params:   []string{"bennu.Ctx"},
			list:     "bennu.Ctx",
			state:    "",
			receiver: "",
		},
		{
			name:     "type parameters",
			templ:    "templ list[T any](xs []T)" + body,
			tmpl:     "list",
			params:   []string{"xs []T"},
			list:     "xs []T",
			state:    "",
			receiver: "",
		},
		{
			name:     "a value receiver",
			templ:    "templ (c Card) view(n int)" + body,
			state:    "type Card struct{ Title string }\n",
			tmpl:     "view",
			receiver: "c Card",
			params:   []string{"n int"},
			list:     "n int",
		},
		{
			name:     "a pointer receiver",
			templ:    "templ (c *Card) view()" + body,
			state:    "type Card struct{ Title string }\n",
			tmpl:     "view",
			receiver: "c *Card",
			params:   nil,
			list:     "",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := map[string]string{"page.templ": "package page\n\n" + c.templ}
			if c.state != "" {
				files["state.go"] = "package page\n\n" + c.state
			}
			p := firstPackage(t, files)
			tmpl := lookupFirstTemplate(t, p)
			sig := tmpl.Decl()
			receiver := ""
			if r, ok := sig.Receiver(); ok {
				receiver = r.String()
			}
			var params []string
			for _, param := range sig.Params() {
				params = append(params, param.String())
			}
			if sig.Name() != c.tmpl || receiver != c.receiver || !slices.Equal(params, c.params) || sig.ParamList() != c.list {
				t.Errorf("got the name %q, the receiver %q, the parameters %q and the list %q; want %q, %q, %q and %q",
					sig.Name(), receiver, params, sig.ParamList(), c.tmpl, c.receiver, c.params, c.list)
			}
		})
	}
}

func TestParam(t *testing.T) {
	p := firstPackage(t, map[string]string{"page.templ": "package page\n\ntempl hello(n int) {\n\t<h1>Hi</h1>\n}\n"})
	tmpl, _ := p.LookupTemplate(firstTemplate(t, p))
	params := tmpl.Decl().Params()
	if len(params) != 1 || params[0].Name() != "n" || params[0].Type().String() != "int" {
		t.Errorf("got the parameters %v, want n of the type int", params)
	}
}

func TestFunctionDecl_IsGeneric(t *testing.T) {
	const state = "package page\n\ntype List[T any] struct{ Items []T }\n"
	for name, c := range map[string]struct {
		templ   string
		generic bool
	}{
		"a template without type parameters":    {templ: "templ view(n int) {\n\t<p>x</p>\n}\n", generic: false},
		"a template with a type parameter":      {templ: "templ view[T any](items []T) {\n\t<p>x</p>\n}\n", generic: true},
		"a receiver type with a type parameter": {templ: "templ (l List[T]) view() {\n\t<p>x</p>\n}\n", generic: true},
	} {
		t.Run(name, func(t *testing.T) {
			p := firstPackage(t, map[string]string{"state.go": state, "page.templ": "package page\n\n" + c.templ})
			tmpl := lookupFirstTemplate(t, p)
			if got := tmpl.Decl().IsGeneric(); got != c.generic {
				t.Errorf("IsGeneric is %v, want %v", got, c.generic)
			}
		})
	}
}
