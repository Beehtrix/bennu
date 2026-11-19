package typecheck_test

import (
	"go/types"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
)

func TestIndex_Signature(t *testing.T) {
	const bennuImport = "import \"github.com/bilus/bennu\"\n\n"
	// bennu.Ctx is itself an alias of this type.
	const runtimeCtx = "github.com/bilus/bennu/internal/livectx.Ctx"
	cases := []struct {
		name  string
		files map[string]string
		file  string
		tmpl  string
		want  []string // each parameter's type, with any alias resolved
	}{
		{
			name:  "no parameter",
			files: map[string]string{"page.templ": "package main\n\ntempl hello() {\n\t<h1>Hi</h1>\n}\n"},
			file:  "page.templ",
			tmpl:  "hello",
		},
		{
			name:  "a parameter of a basic type",
			files: map[string]string{"page.templ": "package main\n\ntempl hello(name string) {\n\t<h1>Hi</h1>\n}\n"},
			file:  "page.templ",
			tmpl:  "hello",
			want:  []string{"string"},
		},
		{
			name: "the Ctx and a type of the package",
			files: map[string]string{
				"state.go":   "package main\n\ntype Counter struct{ N int }\n",
				"page.templ": "package main\n\n" + bennuImport + "templ page(lv bennu.Ctx, c *Counter) {\n\t<h1>Hi</h1>\n}\n",
			},
			file: "page.templ",
			tmpl: "page",
			want: []string{runtimeCtx, "*typecheck.test.Counter"},
		},
		{
			name: "an alias of the Ctx",
			files: map[string]string{
				"state.go":   "package main\n\n" + bennuImport + "type Ctx = bennu.Ctx\n",
				"page.templ": "package main\n\ntempl page(lv Ctx) {\n\t<h1>Hi</h1>\n}\n",
			},
			file: "page.templ",
			tmpl: "page",
			want: []string{runtimeCtx},
		},
		{
			name: "a type of an imported package",
			files: map[string]string{
				"page.templ": "package main\n\nimport \"time\"\n\ntempl hello(at time.Time) {\n\t<h1>Hi</h1>\n}\n",
			},
			file: "page.templ",
			tmpl: "hello",
			want: []string{"time.Time"},
		},
		{
			name: "the second template of a file",
			files: map[string]string{
				"page.templ": "package main\n\ntempl hello() {\n\t<h1>Hi</h1>\n}\n\ntempl other(n int) {\n\t<h1>Hi</h1>\n}\n",
			},
			file: "page.templ",
			tmpl: "other",
			want: []string{"int"},
		},
		{
			name: "a template of a package below",
			files: map[string]string{
				"page.templ":    "package main\n\ntempl hello() {\n\t<h1>Hi</h1>\n}\n",
				"ui/state.go":   "package ui\n\ntype Card struct{ Title string }\n",
				"ui/card.templ": "package ui\n\ntempl View(c Card) {\n\t<h1>Hi</h1>\n}\n",
			},
			file: "ui/card.templ",
			tmpl: "View",
			want: []string{"typecheck.test/ui.Card"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			index, _, trees := check(t, c.files)
			if errs := index.Errors(); len(errs) > 0 {
				t.Fatalf("the check reports %v", errs)
			}
			sig, ok := index.Signature(template(t, trees[c.file], c.tmpl))
			if !ok {
				t.Fatal("the index has no signature for a checked template")
			}
			var got []string
			for v := range sig.Params().Variables() {
				got = append(got, types.Unalias(v.Type()).String())
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("got the parameter types %v, want %v", got, c.want)
			}
		})
	}
}

func TestIndex_Signature_TemplateOfAnotherIndex(t *testing.T) {
	files := map[string]string{"page.templ": "package main\n\ntempl hello() {\n\t<h1>Hi</h1>\n}\n"}
	index, _, _ := check(t, files)
	_, _, others := check(t, files)
	if _, ok := index.Signature(template(t, others["page.templ"], "hello")); ok {
		t.Error("the index has a signature for a template of another index")
	}
}

func TestIndex_Errors(t *testing.T) {
	cases := []struct {
		name  string
		templ string // page.templ after its package clause, which ends on line 2
		lines []int  // the line of each error
		msg   string // a part of the first error's message
	}{
		{
			name:  "an undefined type in a signature",
			templ: "import \"github.com/bilus/bennu\"\n\ntempl page(lv bennu.Ctx, c *Missing) {\n\t<h1>Hi</h1>\n}\n",
			lines: []int{5},
			msg:   "undefined: Missing",
		},
		{
			name:  "a template declared twice",
			templ: "templ a() {\n\t<h1>Hi</h1>\n}\n\ntempl a() {\n\t<h1>Hi</h1>\n}\n",
			lines: []int{3, 7},
			msg:   "other declaration of a",
		},
		{
			name:  "a syntax error in a signature",
			templ: "templ hello(a int,, b) {\n\t<h1>Hi</h1>\n}\n",
			lines: []int{3, 3},
			msg:   "expected ')', found ','",
		},
		{
			name:  "a syntax error in the file's Go code",
			templ: "func broken( {\n\ntempl hello() {\n\t<h1>Hi</h1>\n}\n",
			lines: []int{3},
			msg:   "expected ')', found '{'",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			index, dir, _ := check(t, map[string]string{"page.templ": "package main\n\n" + c.templ})
			errs := index.Errors()
			var lines []int
			for _, e := range errs {
				if e.Path != filepath.Join(dir, "page.templ") || e.Msg == "" {
					t.Errorf("got the error %+v, want a message at page.templ", e)
				}
				lines = append(lines, e.Line)
			}
			if !slices.Equal(lines, c.lines) {
				t.Fatalf("got the errors %v, want one at each of the lines %v", errs, c.lines)
			}
			if c.msg == "" || !strings.Contains(errs[0].Msg, c.msg) {
				t.Errorf("got the message %q, want %q in it", errs[0].Msg, c.msg)
			}
		})
	}
}

func TestBuildIndex_NoSource(t *testing.T) {
	index, err := typecheck.BuildIndex(nil)
	if err != nil {
		t.Fatal(err)
	}
	if errs := index.Errors(); len(errs) != 0 {
		t.Errorf("got the errors %v, want none", errs)
	}
}
