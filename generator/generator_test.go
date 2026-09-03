// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bilus/live-templ/generator"
)

// TestGenerate writes each row's template into a directory of its own, runs
// livegen over it, and checks the statics for an accepted template, and the error when it
// encounters an unsupported node.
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
