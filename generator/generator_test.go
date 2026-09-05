// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/bilus/live-templ/generator"
)

// TestMarkupParser pins the split. Each row is a template body with its expected
// statics and slots, read back from the tree rendering function in the generated
// file, and the last three rows are refusals: an if, a for and a comment. Two
// rows hold void elements, which templ writes without a closing tag.
// livegen runs the generator over one template, in a directory of its own,
// and returns the tree rendering file it wrote.
func livegen(t *testing.T, template string) (string, error) {
	t.Helper()
	dir := t.TempDir()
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

func TestMarkupParser(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		statics []string
		slots   []string
		refuses string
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
			if tc.refuses != "" {
				if err == nil || !strings.Contains(err.Error(), tc.refuses) {
					t.Fatalf("livegen answered %v, want a refusal naming %s", err, tc.refuses)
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
			if !strings.Contains(out, want.String()) {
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

// TestGenerate writes each row's template into a directory of its own, runs
// livegen over it, and checks the statics for an accepted template, and the error when it
// encounters an unsupported node. The last rows cover the event table: its shape,
// that a handler appears once however many attributes name it, and the three
// ways a =live.On= call can miss the state parameter.
func TestGenerate(t *testing.T) {
	tests := []struct {
		name     string
		template string
		want     string
		refuses  string
	}{
		{"one element", "templ p(lv live.Ctx) {\n\t<h1>hi</h1>\n}", `"<h1>hi</h1>"`, ""},
		{"nested elements", "templ p(lv live.Ctx) {\n\t<div><b>hi</b></div>\n}", `"<div><b>hi</b></div>"`, ""},
		{"constant attribute", "templ p(lv live.Ctx) {\n\t<div id=\"x\">hi</div>\n}", `"<div id=\"x\">hi</div>"`, ""},
		{"one slot", "templ p(lv live.Ctx) {\n\t<h1>{ s }</h1>\n}", `t_g1.Set(0, tree.Text(s))`, ""},
		{"a parameter named t", "templ p(lv live.Ctx, t *T) {\n\t<h1>{ t.N }</h1>\n}", `t_g1 := tree.New`, ""},
		{"slot splits the statics", "templ p(lv live.Ctx) {\n\t<h1>{ s }</h1>\n}", `[]string{"<h1>", "</h1>"}`, ""},
		{"parameters reach the signature", "templ p(lv live.Ctx, n int) {\n\t<h1>{ n }</h1>\n}", `func pTree(lv live.Ctx, n int)`, ""},
		{"the imports the signature names", "templ p(lv live.Ctx) {\n\t<h1>hi</h1>\n}", `"github.com/bilus/live-templ/live"`, ""},
		{"a template without lv", "templ p() {\n\t<h1>hi</h1>\n}", "", "first parameter must be lv live.Ctx"},
		{"live.On folds into the statics", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(c.Inc) }>hi</b>\n}", `"<b phx-click=\"Inc\">hi</b>"`, ""},
		{"an expression that is not live.On", "templ p(lv live.Ctx) {\n\t<b x={ y }>hi</b>\n}", "", "want a live.On call"},
		{"live.On around something else", "templ p(lv live.Ctx) {\n\t<b phx-click={ \"x\" + live.On(c.Inc) }>hi</b>\n}", "", "want a live.On call"},
		{"a call that is not On", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.Off(c.Inc) }>hi</b>\n}", "", "want a live.On call"},
		{"On around something that is not a method", "templ p(lv live.Ctx) {\n\t<b phx-click={ live.On(inc) }>hi</b>\n}", "", "want a method"},
		{"the event table", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(c.Inc) }>hi</b>\n}", `func (c *C) LiveHandlers() live.Handlers`, ""},
		{"each handler once, sorted", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(c.Inc) }>a</b><b phx-click={ live.On(c.Dec) }>b</b><b phx-click={ live.On(c.Inc) }>c</b>\n}", "live.Handlers{\"Dec\": c.Dec, \"Inc\": c.Inc}\n", ""},
		{"a handler not on the state parameter", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv.Inc) }>hi</b>\n}", "", "want a method of c"},
		{"a handler on a field", "templ p(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(c.Sub.Inc) }>hi</b>\n}", "", "want a method of the template's state"},
		{"handlers without a state parameter", "templ p(lv live.Ctx) {\n\t<b phx-click={ live.On(c.Inc) }>hi</b>\n}", "", "need a state parameter"},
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
			if tc.refuses != "" {
				if err == nil {
					t.Fatalf("livegen accepted %s", tc.name)
				}
				if !strings.Contains(err.Error(), tc.refuses) {
					t.Fatalf("refused with %v, want a reason naming %s", err, tc.refuses)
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
			if !strings.Contains(string(out), tc.want) {
				t.Fatalf("livegen wrote %s, want %s", out, tc.want)
			}
		})
	}
}
