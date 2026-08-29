// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"
	"strings"
	"testing"
)

// TestCounterTreeMatchesRender checks the hand-written split against templ's
// render: stitching the tree must reproduce the render's bytes for the same count.
func TestCounterTreeMatchesRender(t *testing.T) {
	ctx := context.Background()
	var b strings.Builder
	if err := counterPage(3).Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	tr, err := counterPageTree(ctx, 3)
	if err != nil {
		t.Fatal(err)
	}
	got, err := tr.MarshalHTML()
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != b.String() {
		t.Fatalf("tree stitches to %q, templ renders %q", got, b.String())
	}
}
