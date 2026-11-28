package info_test

import "testing"

func TestTemplate_State(t *testing.T) {
	const (
		head  = "package page\n\nimport \"github.com/bilus/bennu\"\n\n"
		state = "package page\n\ntype Cell struct{ Count int }\n"
	)
	cases := []struct {
		name  string
		templ string // page.templ after its package clause and the import of bennu
		ctx   string // empty for a template without a Ctx to name
		state string // empty for a template without a state
	}{
		{
			name:  "a pointer after the Ctx",
			templ: "templ page(lv bennu.Ctx, c *Cell) {\n\t<p>x</p>\n}\n",
			ctx:   "lv bennu.Ctx",
			state: "c *Cell",
		},
		{
			name:  "more parameters after the state",
			templ: "templ page(view bennu.Ctx, c *Cell, title string) {\n\t<p>x</p>\n}\n",
			ctx:   "view bennu.Ctx",
			state: "c *Cell",
		},
		{
			name:  "the Ctx alone",
			templ: "templ page(lv bennu.Ctx) {\n\t<p>x</p>\n}\n",
			ctx:   "lv bennu.Ctx",
			state: "",
		},
		{
			name:  "a value after the Ctx",
			templ: "templ page(lv bennu.Ctx, title string) {\n\t<p>x</p>\n}\n",
			ctx:   "lv bennu.Ctx",
			state: "",
		},
		{
			name:  "a pointer that is not the parameter after the Ctx",
			templ: "templ page(lv bennu.Ctx, title string, c *Cell) {\n\t<p>x</p>\n}\n",
			ctx:   "lv bennu.Ctx",
			state: "",
		},
		{
			name:  "a Ctx without a name",
			templ: "templ page(_ bennu.Ctx, c *Cell) {\n\t<p>x</p>\n}\n",
			ctx:   "",
			state: "",
		},
		{
			name:  "a plain template",
			templ: "templ page(c *Cell) {\n\t<p>x</p>\n}\n",
			ctx:   "",
			state: "",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := firstPackage(t, map[string]string{"state.go": state, "page.templ": head + c.templ})
			tmpl := lookupFirstTemplate(t, p)
			ctx, hasCtx := tmpl.Ctx()
			if hasCtx != (c.ctx != "") || hasCtx && ctx.String() != c.ctx {
				t.Errorf("got the Ctx %q, %v; want %q", ctx.String(), hasCtx, c.ctx)
			}
			state, hasState := tmpl.State()
			if hasState != (c.state != "") || hasState && state.String() != c.state {
				t.Errorf("got the state %q, %v; want %q", state.String(), hasState, c.state)
			}
		})
	}
}
