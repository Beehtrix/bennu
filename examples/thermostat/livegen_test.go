// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/live-templ/interpreter"
)

// TestThermostatTreeMatchesRender checks the hand-written tree against templ's
// render: stitching the tree must reproduce the render's bytes.
func TestThermostatTreeMatchesRender(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/thermostat", &url.URL{Path: "/thermostat"}, nil, false)
	th := &Thermostat{Temperature: 70}
	var b strings.Builder
	if err := thermostatPage(lv, th).Render(lv, &b); err != nil {
		t.Fatal(err)
	}
	tr, err := thermostatPageTree(lv, th)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(tr.MarshalHTML()); got != b.String() {
		t.Fatalf("tree stitches to %q, templ renders %q", got, b.String())
	}
}
