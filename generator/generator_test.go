// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"bytes"
	"strings"
	"testing"

	parser "github.com/a-h/templ/parser/v2"
)

// TestScope checks the numbering: two names for one base, and a separate count
// per base.
func TestScope(t *testing.T) {
	s := newScope()
	if got := s.fresh("t"); got != "t_g1" {
		t.Errorf("the first t is %s, want t_g1", got)
	}
	if got := s.fresh("t"); got != "t_g2" {
		t.Errorf("the second t is %s, want t_g2", got)
	}
	if got := s.fresh("i"); got != "i_g1" {
		t.Errorf("a second base is %s, want i_g1", got)
	}
}

// TestEmitTree checks the statics for an accepted template, and the error when it
// encounters an unsupported node.
func TestEmitTree(t *testing.T) {
	tests := []struct {
		name     string
		template string
		want     string
		refuses  string
	}{
		{"one element", "templ p() {\n\t<h1>hi</h1>\n}", `"<h1>hi</h1>"`, ""},
		{"nested elements", "templ p() {\n\t<div><b>hi</b></div>\n}", `"<div><b>hi</b></div>"`, ""},
		{"constant attribute", "templ p() {\n\t<div id=\"x\">hi</div>\n}", `"<div id=\"x\">hi</div>"`, ""},
		{"one slot", "templ p() {\n\t<h1>{ s }</h1>\n}", `t_g1.Set(0, tree.Text(s))`, ""},
		{"a parameter named t", "templ p(t *T) {\n\t<h1>{ t.N }</h1>\n}", `t_g1 := tree.New`, ""},
		{"slot splits the statics", "templ p() {\n\t<h1>{ s }</h1>\n}", `[]string{"<h1>", "</h1>"}`, ""},
		{"parameters reach the signature", "templ p(n int) {\n\t<h1>{ n }</h1>\n}", `func pTree(_ context.Context, n int)`, ""},
		{"live.On folds into the statics", "templ p(c *C) {\n\t<b phx-click={ live.On(c.Inc) }>hi</b>\n}", `"<b phx-click=\"Inc\">hi</b>"`, ""},
		{"an expression that is not live.On", "templ p() {\n\t<b x={ y }>hi</b>\n}", "", "want a live.On call"},
		{"live.On around something else", "templ p() {\n\t<b phx-click={ \"x\" + live.On(c.Inc) }>hi</b>\n}", "", "want a live.On call"},
		{"a call that is not On", "templ p(c *C) {\n\t<b phx-click={ live.Off(c.Inc) }>hi</b>\n}", "", "want a live.On call"},
		{"On around something that is not a method", "templ p() {\n\t<b phx-click={ live.On(inc) }>hi</b>\n}", "", "want a method"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tf, err := parser.ParseString("package main\n\n" + tc.template + "\n")
			if err != nil {
				t.Fatal(err)
			}
			var b bytes.Buffer
			err = emitTree(&b, tf.Nodes[0].(*parser.HTMLTemplate))
			if tc.refuses != "" {
				if err == nil {
					t.Fatalf("livegen accepted %s and wrote %s", tc.name, b.String())
				}
				if !strings.Contains(err.Error(), tc.refuses) {
					t.Fatalf("refused with %v, want a reason naming %s", err, tc.refuses)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(b.String(), tc.want) {
				t.Fatalf("statics %s, want %s", b.String(), tc.want)
			}
		})
	}
}
