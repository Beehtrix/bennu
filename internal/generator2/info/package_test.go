package info_test

import (
	"testing"

	"github.com/bilus/bennu/internal/generator2/info"
)

func TestPackage_Template(t *testing.T) {
	cases := []struct {
		name   string
		source string
		tmpl   string
		params string
		live   bool
	}{
		{
			name:   "a plain template",
			source: "package page\n\ntempl hello() {\n\t<h1>Hi</h1>\n}\n",
			tmpl:   "hello",
		},
		{
			name:   "a plain template with a parameter",
			source: "package page\n\ntempl hello(name string) {\n\t<h1>Hi</h1>\n}\n",
			tmpl:   "hello",
			params: "name string",
		},
		{
			name:   "a live template",
			source: "package page\n\nimport \"github.com/bilus/bennu\"\n\ntempl page(lv bennu.Ctx) {\n\t<h1>Hi</h1>\n}\n",
			tmpl:   "page",
			params: "lv bennu.Ctx",
			live:   true,
		},
		{
			name:   "a live template with a second parameter",
			source: "package page\n\nimport \"github.com/bilus/bennu\"\n\ntempl page(lv bennu.Ctx, c *Counter) {\n\t<h1>Hi</h1>\n}\n",
			tmpl:   "page",
			params: "lv bennu.Ctx, c *Counter",
			live:   true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := firstPackage(t, c.source)
			got, ok := p.Template(firstTemplate(t, p))
			if !ok {
				t.Fatal("the package has no entry for its own template")
			}
			if got.Name() != c.tmpl || got.Params() != c.params || got.IsLive() != c.live {
				t.Errorf("got %q, %q, live %v; want %q, %q, live %v",
					got.Name(), got.Params(), got.IsLive(), c.tmpl, c.params, c.live)
			}
		})
	}
}

func TestPackage_Files(t *testing.T) {
	p := firstPackage(t, "package page\n\ntempl hello() {\n\t<h1>Hi</h1>\n}\n")
	p.Files()[0] = info.File{}
	if p.Files()[0].Path() == "" {
		t.Error("a change of the returned files reached the package")
	}
}
