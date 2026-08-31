// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"
	"strings"
	"testing"
)

// TestThermostatTreeMatchesRender checks the hand-written tree against templ's
// render: stitching the tree must reproduce the render's bytes.
func TestThermostatTreeMatchesRender(t *testing.T) {
	ctx := context.Background()
	th := &Thermostat{Temperature: 70}
	var b strings.Builder
	if err := thermostatPage(th).Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	tr, err := thermostatPageTree(ctx, th)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(tr.MarshalHTML()); got != b.String() {
		t.Fatalf("tree stitches to %q, templ renders %q", got, b.String())
	}
}
