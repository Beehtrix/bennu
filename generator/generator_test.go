// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/bilus/live-templ/generator"
)

// TestMarkupParser verifies that markup is parsed correctly.
// livegenIn runs the generator over a template written into dir and
// returns the tree rendering file it wrote.
func livegenIn(t *testing.T, dir, template string) (string, error) {
	t.Helper()
	path := filepath.Join(dir, "p.templ")
	src := "package main\n\nimport \"github.com/bilus/live-templ/live\"\n\n" + template + "\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := generator.Generate(path); err != nil {
		return "", err
	}
	out, err := os.ReadFile(filepath.Join(dir, "p_live.go"))
	if err != nil {
		t.Fatal(err)
	}
	return string(out), nil
}

// livegen runs the generator over a template, in a directory of its own.
func livegen(t *testing.T, template string) (string, error) {
	t.Helper()
	return livegenIn(t, t.TempDir(), template)
}

// withoutDirectives is the generated source with its line directives
// removed, for a check on the code between them.
func withoutDirectives(src string) string {
	return regexp.MustCompile(`/\*line [^*]*\*/`).ReplaceAllString(src, "")
}

func TestMarkupParser(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		statics []string
		slots   []string
		rejects string
	}{
		{"text", "hi", []string{"hi"}, nil, ""},
		{"a slot splits the static", "<h1>{ s }</h1>", []string{"<h1>", "</h1>"}, []string{"s"}, ""},
		{"a slot first", "{ s }<b>x</b>", []string{"", "<b>x</b>"}, []string{"s"}, ""},
		{"a slot last", "<b>x</b>{ s }", []string{"<b>x</b>", ""}, []string{"s"}, ""},
		{"two slots side by side", "{ a }{ b }", []string{"", "", ""}, []string{"a", "b"}, ""},
		{"a slot in each of two elements", "<p>{ a }</p>\n\t<p>{ b }</p>", []string{"<p>", "</p><p>", "</p>"}, []string{"a", "b"}, ""},
		{"nested elements", "<div><b>hi</b></div>", []string{"<div><b>hi</b></div>"}, nil, ""},
		{"an empty element", "<div></div>", []string{"<div></div>"}, nil, ""},
		{"constant attributes", `<a href="x" id="y">z</a>`, []string{`<a href="x" id="y">z</a>`}, nil, ""},
		{"a space between inline elements", "<b>a</b> <i>b</i>", []string{"<b>a</b> <i>b</i>"}, nil, ""},
		{"a newline between inline elements", "<b>a</b>\n\t<i>b</i>", []string{"<b>a</b> <i>b</i>"}, nil, ""},
		{"no space beside a block element", "<div>a</div> <div>b</div>", []string{"<div>a</div><div>b</div>"}, nil, ""},
		{"a space on each side of a slot", "<b>a</b> { s } <i>b</i>", []string{"<b>a</b> ", " <i>b</i>"}, []string{"s"}, ""},
		{"text keeps its quotes", `<p>say "hi"</p>`, []string{`<p>say "hi"</p>`}, nil, ""},
		{"text keeps its entities", "<p>a &amp; b</p>", []string{"<p>a &amp; b</p>"}, nil, ""},
		{"text keeps a backslash", `<p>a\b</p>`, []string{`<p>a\b</p>`}, nil, ""},
		{"text outside ASCII", "<p>zażółć</p>", []string{"<p>zażółć</p>"}, nil, ""},
		{"a void element", "<p>a<br/>b</p>", []string{"<p>a<br>b</p>"}, nil, ""},
		{"a void element with attributes", `<input type="text"/>`, []string{`<input type="text">`}, nil, ""},
		{"an if", "if s != \"\" {\n\t\t<b>x</b>\n\t}", nil, nil, "IfExpression is not supported yet"},
		{"a for", "for _, x := range xs {\n\t\t<b>{ x }</b>\n\t}", nil, nil, "ForExpression is not supported yet"},
		{"a comment", "<!-- note -->\n\t<b>x</b>", nil, nil, "HTMLComment is not supported yet"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := livegen(t, "templ p(lv live.Ctx, s, a, b string, xs []string) {\n\t"+tc.body+"\n}")
			if tc.rejects != "" {
				if err == nil || !strings.Contains(err.Error(), tc.rejects) {
					t.Fatalf("livegen answered %v, want a rejection naming %s", err, tc.rejects)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var want strings.Builder
			fmt.Fprintf(&want, "\tt_g1 := tree.New([]string{%s})\n", quoted(tc.statics))
			for i, expr := range tc.slots {
				fmt.Fprintf(&want, "\tt_g1.Set(%d, tree.Text(%s))\n", i, expr)
			}
			if !strings.Contains(withoutDirectives(out), want.String()) {
				t.Fatalf("livegen wrote\n%s\nwant\n%s", out, want.String())
			}
		})
	}
}

// quoted is the statics as they appear in the generated file: Go string
// literals, comma separated.
func quoted(statics []string) string {
	q := make([]string, len(statics))
	for i, s := range statics {
		q[i] = strconv.Quote(s)
	}
	return strings.Join(q, ", ")
}

// TestGenerate verifies the =Generate= function works correctly.
func TestGenerate(t *testing.T) {
	tests := []struct {
		name     string
		template string
		want     string
		rejects  string
	}{
		{"one element", "templ p(lv live.Ctx) {\n\t<h1>hi</h1>\n}", `"<h1>hi</h1>"`, ""},
		{"nested elements", "templ p(lv live.Ctx) {\n\t<div><b>hi</b></div>\n}", `"<div><b>hi</b></div>"`, ""},
		{"constant attribute", "templ p(lv live.Ctx) {\n\t<div id=\"x\">hi</div>\n}", `"<div id=\"x\">hi</div>"`, ""},
		{"one slot", "templ p(lv live.Ctx) {\n\t<h1>{ s }</h1>\n}", `t_g1.Set(0, tree.Text(s))`, ""},
		{"a parameter named t", "templ p(lv live.Ctx, t *T) {\n\t<h1>{ t.N }</h1>\n}", `t_g1 := tree.New`, ""},
		{"slot splits the statics", "templ p(lv live.Ctx) {\n\t<h1>{ s }</h1>\n}", `[]string{"<h1>", "</h1>"}`, ""},
		{"parameters reach the signature", "templ p(lv live.Ctx, n int) {\n\t<h1>{ n }</h1>\n}", `func pTree(lv live.Ctx, n int)`, ""},
		{"the imports the signature names", "templ p(lv live.Ctx) {\n\t<h1>hi</h1>\n}", `"github.com/bilus/live-templ/live"`, ""},
		{"a template without lv", "templ p() {\n\t<h1>hi</h1>\n}", "", "first parameter must be live.Ctx"},
		{"live.On opens a slot for the event name", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Inc) }>hi</b>\n}", `tree.New([]string{"<b phx-click=\"", "\">hi</b>"})`, ""},
		{"the event name slot calls On with the template's ctx", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Inc) }>hi</b>\n}", `tree.Text(live.On(lv, c.Inc))`, ""},
		{"the ctx by another name", "templ p(l live.Ctx, c *C) {\n\t<b phx-click={ live.On(l, c.Inc) }>hi</b>\n}", `tree.Text(live.On(l, c.Inc))`, ""},
		{"On without the ctx", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(c.Inc) }>hi</b>\n}", "", "want a live.On(lv, method) call"},
		{"On with another ctx", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(other, c.Inc) }>hi</b>\n}", "", "the template's ctx"},
		{"an event attribute that is not live.On", "templ p(lv live.Ctx) {\n\t<b phx-click={ y }>hi</b>\n}", "", "want a live.On(lv, method) call"},
		{"live.On around something else", "templ p(lv live.Ctx) {\n\t<b phx-click={ \"x\" + live.On(lv, c.Inc) }>hi</b>\n}", "", "want a live.On(lv, method) call"},
		{"a call that is not On", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.Off(c.Inc) }>hi</b>\n}", "", "want a live.On(lv, method) call"},
		{"On around something that is not a method", "templ p(lv live.Ctx) {\n\t<b phx-click={ live.On(lv, inc) }>hi</b>\n}", "", "want a method"},
		{"the dispatch table", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Inc) }>hi</b>\n}", `func (c *C) DispatchTable() live.DispatchTable`, ""},
		{"each handler once, sorted", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Inc) }>a</b><b phx-click={ live.On(lv, c.Dec) }>b</b><b phx-click={ live.On(lv, c.Inc) }>c</b>\n}", "\"C:Dec\": func(lv live.Ctx, _ live.Event) error {\n\t\t\tc.Dec(lv)\n\t\t\treturn nil\n\t\t},\n\t\t\"C:Inc\": func(", ""},
		{"a handler not on the state parameter", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, lv.Inc) }>hi</b>\n}", "", "want a method of c"},
		{"a handler on a field", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Sub.Inc) }>hi</b>\n}", "", "embeds form.Form"},
		{"handlers without a state parameter", "templ p(lv live.Ctx) {\n\t<b phx-click={ live.On(lv, c.Inc) }>hi</b>\n}", "", "need a state parameter"},
		{"an attribute expression opens a slot inside the quotes", "templ p(lv live.Ctx, s string) {\n\t<p class={ s }>x</p>\n}", `tree.New([]string{"<p class=\"", "\">x</p>"})`, ""},
		{"a URL attribute goes through the sanitizer", "templ p(lv live.Ctx, u string) {\n\t<a href={ u }>x</a>\n}", `tree.Text(live.URL(u))`, ""},
		{"a boolean attribute comes and goes with its expression", "templ p(lv live.Ctx, b bool) {\n\t<input checked?={ b }/>\n}", `tree.If(b, " checked")`, ""},
		{"a constant boolean attribute", "templ p(lv live.Ctx) {\n\t<input checked/>\n}", `"<input checked>"`, ""},
		{"a script attribute", "templ p(lv live.Ctx, s string) {\n\t<b onclick={ s }>x</b>\n}", "", "not supported yet"},
		{"the style attribute", "templ p(lv live.Ctx, s string) {\n\t<b style={ s }>x</b>\n}", "", "not supported yet"},
		{"spread attributes", "templ p(lv live.Ctx, a templ.Attributes) {\n\t<b { a... }>x</b>\n}", "", "not supported yet"},
		{"a conditional attribute", "templ p(lv live.Ctx, b bool) {\n\t<b if b { class=\"x\" }>x</b>\n}", "", "not supported yet"},
		{"a component call nests the callee's tree", "templ p(lv live.Ctx, b *B) {\n\t<div>@child(lv.WithID(\"Left\"), &b.Left)</div>\n}", "child_g1, err_g1 := childTree(lv.WithID(\"Left\"), &b.Left)\n\tif err_g1 != nil {\n\t\treturn nil, err_g1\n\t}\n\tt_g1.Set(0, child_g1)", ""},
		{"a component call passes its other arguments along", "templ p(lv live.Ctx, b *B) {\n\t<div>@child(lv.WithID(\"Left\"), &b.Left, \"title\")</div>\n}", "childTree(lv.WithID(\"Left\"), &b.Left, \"title\")", ""},
		{"the DispatchTarget method", "templ p(lv live.Ctx, b *B) {\n\t<div>@child(lv.WithID(\"Left\"), &b.Left)</div><div>@child(lv.WithID(\"Right\"), &b.Right)</div>\n}", "func (b *B) DispatchTarget(id string) (any, bool) {\n\tswitch id {\n\tcase \"Left\":\n\t\treturn &b.Left, true\n\tcase \"Right\":\n\t\treturn &b.Right, true\n\t}\n\treturn nil, false\n}", ""},
		{"an inlined entry for a callee in the file", "templ child(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Inc) }>x</b>\n}\n\ntempl p(lv live.Ctx, b *B) {\n\t<div>@child(lv.WithID(\"Left\"), &b.Left)</div>\n}", "\"Left/C:Inc\": func(lv live.Ctx, _ live.Event) error {\n\t\t\tc := &b.Left\n\t\t\tc.Inc(lv.WithID(\"Left\"))\n\t\t\treturn nil\n\t\t},", ""},
		{"a component call without WithID", "templ child(lv live.Ctx, c *C) {\n\t<b>x</b>\n}\n\ntempl p(lv live.Ctx, b *B) {\n\t<div>@child(lv, &b.Left)</div>\n}", "child_g1, err_g1 := childTree(lv, &b.Left)", ""},
		{"an unreadable callee without WithID", "templ p(lv live.Ctx, b *B) {\n\t<div>@child(lv, &b.Left)</div>\n}", "", "name the instance with lv.WithID"},
		{"a callee's type named by a call without WithID", "templ child(lv live.Ctx, c *C) {\n\t<b>x</b>\n}\n\ntempl p(lv live.Ctx, b *B) {\n\t<div>@child(lv, &b.Left)</div>\n}", "case \"C\":\n\t\treturn &b.Left, true", ""},
		{"two instances of one type without WithID", "templ child(lv live.Ctx, c *C) {\n\t<b>x</b>\n}\n\ntempl p(lv live.Ctx, b *B) {\n\t<div>@child(lv, &b.Left)</div><div>@child(lv, &b.Right)</div>\n}", "", "two instances of C"},
		{"an id from an expression", "templ p(lv live.Ctx, b *B) {\n\t<div>@child(lv.WithID(b.Name), &b.Left)</div>\n}", "", "literal id"},
		{"an id with a slash", "templ p(lv live.Ctx, b *B) {\n\t<div>@child(lv.WithID(\"a/b\"), &b.Left)</div>\n}", "", "slash"},
		{"the same id twice", "templ p(lv live.Ctx, b *B) {\n\t<div>@child(lv.WithID(\"Left\"), &b.Left)</div><div>@child(lv.WithID(\"Left\"), &b.Right)</div>\n}", "", "used twice"},
		{"a component call without a state", "templ p(lv live.Ctx, b *B) {\n\t<div>@child(lv.WithID(\"Left\"))</div>\n}", "", "the state"},
		{"a component call with children", "templ p(lv live.Ctx, b *B) {\n\t<div>@child(lv.WithID(\"Left\"), &b.Left) { <b>x</b> }</div>\n}", "", "not supported yet"},
		{"a component from another package", "templ p(lv live.Ctx, b *B) {\n\t<div>@ui.child(lv.WithID(\"Left\"), &b.Left)</div>\n}", "", "this package"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "p.templ")
			src := "package main\n\nimport \"github.com/bilus/live-templ/live\"\n\n" + tc.template + "\n"
			if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			err := generator.Generate(path)
			if tc.rejects != "" {
				if err == nil {
					t.Fatalf("livegen accepted %s", tc.name)
				}
				if !strings.Contains(err.Error(), tc.rejects) {
					t.Fatalf("rejected with %v, want a reason naming %s", err, tc.rejects)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			out, err := os.ReadFile(filepath.Join(dir, "p_live.go"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(withoutDirectives(string(out)), tc.want) {
				t.Fatalf("livegen wrote %s, want %s", out, tc.want)
			}
		})
	}
}

// TestParameters checks what livegen writes to bind =phx-value= attributes to
// handler parameters, or why it fails.
// livegenWith runs the generator over a template beside the Go source of
// its state type, so the scan has methods to read.
func livegenWith(t *testing.T, state, template string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	src := "package main\n\nimport \"github.com/bilus/live-templ/live\"\n\n" + state + "\n"
	if err := os.WriteFile(filepath.Join(dir, "state.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return livegenIn(t, dir, template)
}

func TestParameters(t *testing.T) {
	add := "type C struct{}\n\nfunc (c *C) Add(lv live.Ctx, n int) {}\n"
	tests := []struct {
		name     string
		state    string
		template string
		want     string
		rejects  string
	}{
		{"a parameter binds from its attribute", add, "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Add) } phx-value-n=\"5\">hi</b>\n}", `n_g1, err_g1 := live.Param[int](e_g1, "n")`, ""},
		{"the entry passes the bound value", add, "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Add) } phx-value-n=\"5\">hi</b>\n}", `c.Add(lv, n_g1)`, ""},
		{"the attribute may come first", add, "templ p(lv live.Ctx, c *C) {\n\t<b phx-value-n=\"5\" phx-click={ live.On(lv, c.Add) }>hi</b>\n}", `c.Add(lv, n_g1)`, ""},
		{"two parameters bind in order", "type C struct{}\n\nfunc (c *C) Move(lv live.Ctx, x int, y string) {}\n", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Move) } phx-value-x=\"1\" phx-value-y=\"a\">hi</b>\n}", `c.Move(lv, x_g1, y_g1)`, ""},
		{"two handlers on one element share its values", "type C struct{}\n\nfunc (c *C) Add(lv live.Ctx, n int) {}\n\nfunc (c *C) Key(lv live.Ctx, k string) {}\n", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Add) } phx-keyup={ live.On(lv, c.Key) } phx-value-n=\"5\" phx-value-k=\"x\">hi</b>\n}", `c.Key(lv, k_g1)`, ""},
		{"a handler without parameters ignores the event", "type C struct{}\n\nfunc (c *C) Inc(lv live.Ctx) {}\n", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Inc) }>hi</b>\n}", `"C:Inc": func(lv live.Ctx, _ live.Event) error {`, ""},
		{"a method the scan cannot see is called as written", "type B struct{}\n\nfunc (b *B) Reset(lv live.Ctx) {}\n\ntype C struct{ B }\n", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Reset) }>hi</b>\n}", `c.Reset(lv)`, ""},
		{"a missing attribute", add, "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Add) }>hi</b>\n}", "", "Add wants phx-value-n"},
		{"an attribute no handler takes", add, "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Add) } phx-value-n=\"5\" phx-value-x=\"1\">hi</b>\n}", "", "no handler takes phx-value-x"},
		{"a literal of the wrong type", add, "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Add) } phx-value-n=\"five\">hi</b>\n}", "", "Add wants int"},
		{"a type livegen cannot bind", "type C struct{}\n\nfunc (c *C) Add(lv live.Ctx, n []int) {}\n", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Add) } phx-value-n=\"5\">hi</b>\n}", "", "cannot bind"},
		{"a handler without lv", "type C struct{}\n\nfunc (c *C) Add(n int) {}\n", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Add) } phx-value-n=\"5\">hi</b>\n}", "", "first parameter must be lv live.Ctx"},
		{"an expression opens a slot inside the attribute", add, "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Add) } phx-value-n={ c.N }>hi</b>\n}", `tree.New([]string{"<b phx-click=\"", "\" phx-value-n=\"", "\">hi</b>"})`, ""},
		{"an expression gets a witness for the parameter's type", add, "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Add) } phx-value-n={ c.N }>hi</b>\n}", `tree.Text(live.Arg[int](/*line `, ""},
		{"the directives return to the generated file", add, "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Add) } phx-value-n={ c.N }>hi</b>\n}", `c.N/*line `, ""},
		{"a component call's arguments carry directives", add, "templ p(lv live.Ctx, c *C) {\n\t<div>@child(lv.WithID(\"Left\"), &c.Left)</div>\n}", `p.templ:6:14*/lv.WithID("Left"), &c.Left/*line `, ""},
		{"an expression is left to the compiler", add, "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Add) } phx-value-n={ \"five\" }>hi</b>\n}", `live.Arg[int](`, ""},
		{"one expression for two handlers of different types", "type C struct{}\n\nfunc (c *C) Add(lv live.Ctx, n int) {}\n\nfunc (c *C) Key(lv live.Ctx, n string) {}\n", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Add) } phx-keyup={ live.On(lv, c.Key) } phx-value-n={ c.N }>hi</b>\n}", "", "Add wants int, Key wants string"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := livegenWith(t, tc.state, tc.template)
			if tc.rejects != "" {
				if err == nil || !strings.Contains(err.Error(), tc.rejects) {
					t.Fatalf("livegen answered %v, want a rejection naming %s", err, tc.rejects)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out, tc.want) {
				t.Fatalf("livegen wrote\n%s\nwant %s", out, tc.want)
			}
		})
	}
}

// TestInliningReachesASiblingFile checks that a callee in another file of the
// directory gets its handlers inlined into the page's table. Without it livegen
// could read only the page's own file.
func TestInliningReachesASiblingFile(t *testing.T) {
	dir := t.TempDir()
	child := "package main\n\nimport \"github.com/bilus/live-templ/live\"\n\ntempl child(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Inc) }>x</b>\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "child.templ"), []byte(child), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := livegenIn(t, dir, "templ p(lv live.Ctx, b *B) {\n\t<div>@child(lv.WithID(\"Left\"), &b.Left)</div>\n}")
	if err != nil {
		t.Fatal(err)
	}
	if want := "\"Left/C:Inc\": func(lv live.Ctx, _ live.Event) error {\n\t\t\tc := &b.Left\n\t\t\tc.Inc(lv.WithID(\"Left\"))"; !strings.Contains(out, want) {
		t.Fatalf("livegen wrote %s, want %s", out, want)
	}
}

// TestInliningNestsTwoLevels checks that an instance inside an instance gets its
// entry under both ids, with the second step in a block of its own. Without it
// livegen could leave out a second level, or write an entry that does not
// compile when the two templates name their state parameters alike.
func TestInliningNestsTwoLevels(t *testing.T) {
	out, err := livegen(t, "templ leaf(lv live.Ctx, c *L) {\n\t<b phx-click={ live.On(lv, c.Open) }>x</b>\n}\n\ntempl mid(lv live.Ctx, c *M) {\n\t<div>@leaf(lv.WithID(\"Inner\"), &c.Inner)</div>\n}\n\ntempl p(lv live.Ctx, b *B) {\n\t<div>@mid(lv.WithID(\"Left\"), &b.Left)</div>\n}")
	if err != nil {
		t.Fatal(err)
	}
	want := "\"Left/Inner/L:Open\": func(lv live.Ctx, _ live.Event) error {\n\t\t\tc := &b.Left\n\t\t\t{\n\t\t\t\tc := &c.Inner\n\t\t\t\tc.Open(lv.WithID(\"Left\").WithID(\"Inner\"))\n\t\t\t\treturn nil\n\t\t\t}\n\t\t},"
	if !strings.Contains(out, want) {
		t.Fatalf("livegen wrote %s, want %s", out, want)
	}
}

// TestInliningStopsAtAnUnknownCallee checks that a page with a callee missing
// from the package does not get a table, and gets =DispatchTarget= for the
// walk. Without it such a page could get an empty table, or lack the method for
// the walk.
func TestInliningStopsAtAnUnknownCallee(t *testing.T) {
	out, err := livegen(t, "templ p(lv live.Ctx, b *B) {\n\t<div>@child(lv.WithID(\"Left\"), &b.Left)</div>\n}")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "DispatchTable()") {
		t.Fatalf("livegen wrote a table for a page without reachable handlers:\n%s", out)
	}
	if !strings.Contains(out, "DispatchTarget(id string)") {
		t.Fatalf("livegen wrote no DispatchTarget:\n%s", out)
	}
}

// TestInliningStopsAtACycle checks that a template that calls itself does not
// get an inlined entry, and gets =DispatchTarget=. Without it the recursion in
// =entries= would run without end.
func TestInliningStopsAtACycle(t *testing.T) {
	out, err := livegen(t, "templ node(lv live.Ctx, n *N) {\n\t<div><b phx-click={ live.On(lv, n.Open) }>x</b>@node(lv.WithID(\"Child\"), n.Child)</div>\n}")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "Child/N:Open") || !strings.Contains(out, "DispatchTarget(id string)") {
		t.Fatalf("livegen wrote %s, want no inlined entry and a DispatchTarget", out)
	}
}

// TestFormHandlers checks livegen's entries and rejections for handlers on form fields.
func TestFormHandlers(t *testing.T) {
	state := "import \"github.com/bilus/live-templ/form\"\n\ntype S struct {\n\tMyForm Profile\n\tOther  Profile\n\tNotes  Notes\n}\n\ntype Profile struct{ form.Form }\n\nfunc (p *Profile) Validate(lv live.Ctx) {}\n\ntype Notes struct{}\n\nfunc (n *Notes) Add(lv live.Ctx) {}\n"
	tests := []struct {
		name     string
		template string
		want     string
		rejects  string
	}{
		{"an entry under the form's type calls the method on the field", "templ p(lv live.Ctx, s *S) {\n\t<form phx-change={ live.On(lv, s.MyForm.Validate) }></form>\n}", "\"Profile:Validate\": func(lv live.Ctx, _ live.Event) error {\n\t\t\ts.MyForm.Validate(lv)\n\t\t\treturn nil\n\t\t},", ""},
		{"an inlined entry calls the method on the local's field", "templ panel(lv live.Ctx, s *S) {\n\t<form phx-change={ live.On(lv, s.MyForm.Validate) }></form>\n}\n\ntempl p(lv live.Ctx, b *B) {\n\t<div>@panel(lv.WithID(\"Left\"), &b.Left)</div>\n}", "\"Left/Profile:Validate\": func(lv live.Ctx, _ live.Event) error {\n\t\t\ts := &b.Left\n\t\t\ts.MyForm.Validate(lv.WithID(\"Left\"))", ""},
		{"a field whose type does not embed form.Form", "templ p(lv live.Ctx, s *S) {\n\t<form phx-change={ live.On(lv, s.Notes.Add) }></form>\n}", "", "embeds form.Form"},
		{"a field missing from the state", "templ p(lv live.Ctx, s *S) {\n\t<form phx-change={ live.On(lv, s.Missing.Validate) }></form>\n}", "", "embeds form.Form"},
		{"a method past a form field", "templ p(lv live.Ctx, s *S) {\n\t<form phx-change={ live.On(lv, s.MyForm.Inner.Validate) }></form>\n}", "", "or of a form field"},
		{"two form fields of one type", "templ p(lv live.Ctx, s *S) {\n\t<form phx-change={ live.On(lv, s.MyForm.Validate) }></form>\n\t<form phx-change={ live.On(lv, s.Other.Validate) }></form>\n}", "", "two form fields of type Profile"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := livegenWith(t, state, tc.template)
			if tc.rejects != "" {
				if err == nil || !strings.Contains(err.Error(), tc.rejects) {
					t.Fatalf("livegen answered %v, want a rejection naming %s", err, tc.rejects)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out, tc.want) {
				t.Fatalf("livegen wrote\n%s\nwant %s", out, tc.want)
			}
		})
	}
}

// TestCompileContract compiles the fixtures and matches the compiler's messages:
// too many arguments for the promoted method without =lv=, an undefined method
// for the one the state lacks, and for the mismatch, a string where an int is
// wanted, reported at the template's line and column. The undefined method is
// reported there too, since the event name slot names it, and again at its line
// in the dispatch table.
// compileFixture runs livegen over a fixture directory, copied into a
// module of its own that replaces live-templ with this checkout, and
// returns what the Go compiler said about the result: nothing when it
// compiled. A fixture holds a template and the Go source it names.
func compileFixture(t *testing.T, name string) string {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command on the path")
	}
	dir := t.TempDir()
	src := filepath.Join("testdata", name)
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		data, err := os.ReadFile(filepath.Join(src, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, entry.Name()), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	gomod := fmt.Sprintf("module fixture\n\n%s\n\nrequire github.com/bilus/live-templ v0.0.0\n\nreplace github.com/bilus/live-templ => %s\n", goDirective(t, root), root)
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := generator.Generate(filepath.Join(dir, "p.templ")); err != nil {
		t.Fatalf("livegen rejected the fixture: %v", err)
	}
	tidy := exec.Command("go", "mod", "tidy")
	tidy.Dir = dir
	if out, err := tidy.CombinedOutput(); err != nil {
		t.Fatalf("go mod tidy: %v\n%s", err, out)
	}
	build := exec.Command("go", "build", ".")
	build.Dir = dir
	out, _ := build.CombinedOutput()
	return string(out)
}

// goDirective is the go line of the module's go.mod, so a fixture module
// builds under the same language version.
func goDirective(t *testing.T, root string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "go ") {
			return line
		}
	}
	t.Fatal("go.mod has no go directive")
	return ""
}

func TestCompileContract(t *testing.T) {
	tests := []struct {
		fixture string
		wants   []string
	}{
		{"promoted", []string{"too many arguments in call to t.Reset"}},
		{"missing", []string{"t.Missing undefined"}},
		{"mismatch", []string{"p.templ:8:58: cannot use t.Name (variable of type string) as int value in argument to live.Arg[int]", "p.templ:9:36: t.Missing undefined", "p_live.go:23:6: t.Missing undefined"}},
	}
	for _, tc := range tests {
		t.Run(tc.fixture, func(t *testing.T) {
			out := compileFixture(t, tc.fixture)
			for _, want := range tc.wants {
				if !strings.Contains(out, want) {
					t.Fatalf("the compiler said %q, want %s", out, want)
				}
			}
		})
	}
}
