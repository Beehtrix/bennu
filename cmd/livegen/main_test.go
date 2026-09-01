// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"bytes"
	"strings"
	"testing"

	parser "github.com/a-h/templ/parser/v2"
)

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
		{"attributes", "templ p() {\n\t<div id=\"x\">hi</div>\n}", "", "attributes"},
		{"parameters", "templ p(n int) {\n\t<h1>hi</h1>\n}", "", "parameters"},
		{"expressions", "templ p() {\n\t<h1>{ s }</h1>\n}", "", "StringExpression"},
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
