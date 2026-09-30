// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/bilus/live-templ/interpreter"
)

// TestDashboardTreeMatchesRender compares HTML from both renderers
// for a dashboard with 60 issues.
func TestDashboardTreeMatchesRender(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/dashboard", &url.URL{Path: "/dashboard"}, nil, false)
	d := newDashboard(60)
	var b strings.Builder
	if err := dashboardPage(lv, d).Render(lv, &b); err != nil {
		t.Fatal(err)
	}
	tr, err := dashboardPageTree(lv, d)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(tr.MarshalHTML()); got != b.String() {
		t.Fatalf("tree stitches to %q, templ renders %q", got, b.String())
	}
}

// BenchmarkDeadRender measures HTML rendering at 25, 100, and 400 issues
// with templ's Render and the render tree's MarshalHTML.
func BenchmarkDeadRender(b *testing.B) {
	for _, issues := range []int{25, 100, 400} {
		d := newDashboard(issues)
		lv := interpreter.NewCtx(b.Context(), "/dashboard", &url.URL{Path: "/dashboard"}, nil, false)
		b.Run(fmt.Sprintf("issues=%d/html", issues), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var s strings.Builder
				if err := dashboardPage(lv, d).Render(lv, &s); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(fmt.Sprintf("issues=%d/tree", issues), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				tlv := lv.WithContext(templ.InitializeContext(lv))
				tr, err := dashboardPageTree(tlv, d)
				if err != nil {
					b.Fatal(err)
				}
				_ = tr.MarshalHTML()
			}
		})
	}
}
