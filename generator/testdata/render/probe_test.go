// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package fixture_test

import (
	"encoding/json"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"fixture"

	"github.com/bilus/live-templ/interpreter"
)

// rendering holds a template's two renders with one state, or the error of either.
type rendering struct{ Templ, Tree, Error string }

// TestProbe renders every case both ways, in every state, into report.json.
func TestProbe(t *testing.T) {
	report := map[string]map[string]rendering{}
	for name, c := range fixture.Cases {
		report[name] = map[string]rendering{}
		for state, s := range fixture.States() {
			report[name][state] = render(t, c, s)
		}
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("report.json", data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// render renders a case with templ and as a tree.
func render(t *testing.T, c fixture.Case, s *fixture.S) rendering {
	lv := interpreter.NewCtx(t.Context(), "/p", &url.URL{Path: "/p"}, nil, false)
	var b strings.Builder
	if err := c.Render(lv, s).Render(lv, &b); err != nil {
		return rendering{Error: "templ: " + err.Error()}
	}
	// a fresh templ context, as View gives every render
	tr, err := c.Tree(lv.WithContext(templ.InitializeContext(lv)), s)
	if err != nil {
		return rendering{Error: "tree: " + err.Error()}
	}
	return rendering{Templ: b.String(), Tree: string(tr.MarshalHTML())}
}
