// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/tree"
	"github.com/bilus/live-templ/wire"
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
			run := renderPath(b, "tree", d)
			b.ReportAllocs()
			for b.Loop() {
				run()
			}
		})
	}
}

// BenchmarkLiveRender measures the join and an event at 25, 100, and 400 issues.
func BenchmarkLiveRender(b *testing.B) {
	for _, issues := range []int{25, 100, 400} {
		for _, path := range []string{"join", "event"} {
			b.Run(fmt.Sprintf("issues=%d/%s", issues, path), func(b *testing.B) {
				run := renderPath(b, path, newDashboard(issues))
				b.ReportAllocs()
				for b.Loop() {
					run()
				}
			})
		}
	}
}

// renderPath returns a function for one render along the tree, join or event path.
func renderPath(tb testing.TB, path string, d *Dashboard) func() {
	lv := interpreter.NewCtx(tb.Context(), "/dashboard", &url.URL{Path: "/dashboard"}, nil, path != "tree")
	render := func() *tree.Tree {
		t, err := dashboardPageTree(lv.WithContext(templ.InitializeContext(lv)), d)
		if err != nil {
			tb.Fatal(err)
		}
		return t
	}
	switch path {
	case "tree":
		return func() { _ = render().MarshalHTML() }
	case "join":
		return func() {
			if _, err := wire.Rendered(render()); err != nil {
				tb.Fatal(err)
			}
		}
	case "event":
		old := render()
		return func() {
			d.Issues[5].Select(lv)
			t := render()
			c, changed := tree.Compare(old, t)
			if !changed {
				tb.Fatal("selecting an issue changed nothing")
			}
			if _, err := wire.Diff(c); err != nil {
				tb.Fatal(err)
			}
			old = t
		}
	}
	tb.Fatalf("no render path %q", path)
	return nil
}
