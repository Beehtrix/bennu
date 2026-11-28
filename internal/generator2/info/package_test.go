package info_test

import (
	"testing"

	"github.com/bilus/bennu/internal/generator2/info"
)

func TestPackage_LookupTemplate(t *testing.T) {
	const (
		head      = "package page\n\n"
		bennu     = "import \"github.com/bilus/bennu\"\n\n"
		body      = " {\n\t<h1>Hi</h1>\n}\n"
		stateHead = "package page\n\n"
	)
	cases := []struct {
		name   string
		templ  string // page.templ after its package clause
		state  string // state.go after its package clause, when not empty
		files  map[string]string
		tmpl   string
		params string
		live   bool
	}{
		{
			name:   "a plain template",
			templ:  "templ hello()" + body,
			tmpl:   "hello",
			state:  "",
			files:  nil,
			params: "",
			live:   false,
		},
		{
			name:   "a plain template with a parameter",
			templ:  "templ hello(name string)" + body,
			tmpl:   "hello",
			params: "name string",
			state:  "",
			files:  nil,
			live:   false,
		},
		{
			name:   "a live template",
			templ:  bennu + "templ page(lv bennu.Ctx)" + body,
			tmpl:   "page",
			params: "lv bennu.Ctx",
			live:   true,
			state:  "",
			files:  nil,
		},
		{
			name:   "a live template with a second parameter",
			templ:  bennu + "templ page(lv bennu.Ctx, c *Counter)" + body,
			state:  "type Counter struct{ N int }\n",
			tmpl:   "page",
			params: "lv bennu.Ctx, c *Counter",
			live:   true,
			files:  nil,
		},
		{
			name:   "an alias of the Ctx",
			templ:  "templ page(lv Ctx)" + body,
			state:  bennu + "type Ctx = bennu.Ctx\n",
			tmpl:   "page",
			params: "lv Ctx",
			live:   true,
			files:  nil,
		},
		{
			name:   "the runtime under another import name",
			templ:  "import b \"github.com/bilus/bennu\"\n\ntempl page(lv b.Ctx)" + body,
			tmpl:   "page",
			params: "lv b.Ctx",
			live:   true,
			state:  "",
			files:  nil,
		},
		{
			name:   "a pointer to the Ctx as the second parameter",
			templ:  bennu + "templ page(n int, lv *bennu.Ctx)" + body,
			tmpl:   "page",
			params: "n int, lv *bennu.Ctx",
			state:  "",
			files:  nil,
			live:   false,
		},
		{
			name:   "a Ctx type of the package itself",
			templ:  "templ page(lv Ctx)" + body,
			state:  "type Ctx struct{}\n",
			tmpl:   "page",
			params: "lv Ctx",
			files:  nil,
			live:   false,
		},
		{
			name:   "another type of the runtime",
			templ:  bennu + "templ page(a bennu.Attr)" + body,
			tmpl:   "page",
			params: "a bennu.Attr",
			state:  "",
			files:  nil,
			live:   false,
		},
		{
			name:   "a Ctx of another package named bennu",
			templ:  "import \"info.test/bennu\"\n\ntempl page(lv bennu.Ctx)" + body,
			files:  map[string]string{"bennu/ctx.go": "package bennu\n\ntype Ctx struct{}\n"},
			tmpl:   "page",
			params: "lv bennu.Ctx",
			state:  "",
			live:   false,
		},
		{
			name:   "the Ctx as the second parameter",
			templ:  bennu + "templ page(n int, lv bennu.Ctx)" + body,
			tmpl:   "page",
			params: "n int, lv bennu.Ctx",
			state:  "",
			files:  nil,
			live:   false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := map[string]string{"page.templ": head + c.templ}
			if c.state != "" {
				files["state.go"] = stateHead + c.state
			}
			for name, text := range c.files {
				files[name] = text
			}
			p := firstPackage(t, files)
			got := lookupFirstTemplate(t, p)
			sig := got.Decl()
			if sig.Name() != c.tmpl || sig.ParamList() != c.params || got.IsLive() != c.live {
				t.Errorf("got %q, %q, live %v; want %q, %q, live %v",
					sig.Name(), sig.ParamList(), got.IsLive(), c.tmpl, c.params, c.live)
			}
		})
	}
}

func TestPackage_Files(t *testing.T) {
	p := firstPackage(t, hello)
	p.Files()[0] = info.TemplFile{}
	if p.Files()[0].Path() == "" {
		t.Error("a change of the returned files reached the package")
	}
}
