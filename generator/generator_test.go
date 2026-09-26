// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bilus/live-templ/generator"
	"github.com/bilus/live-templ/internal/scenarios"
)

// TestMarkupParser verifies that markup is parsed correctly.
func TestMarkupParser(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		statics []string
		slots   []string
		rejects string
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
			if tc.rejects != "" {
				if err == nil || !strings.Contains(err.Error(), tc.rejects) {
					t.Fatalf("livegen answered %v, want a rejection naming %s", err, tc.rejects)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var want strings.Builder
			fmt.Fprintf(&want, "\tt_qd1 := tree.New([]string{%s})\n", quoted(tc.statics))
			for i, expr := range tc.slots {
				fmt.Fprintf(&want, "\tt_qd1.Set(%d, tree.Text(%s))\n", i, expr)
			}
			if !strings.Contains(withoutDirectives(out), want.String()) {
				t.Fatalf("livegen wrote\n%s\nwant\n%s", out, want.String())
			}
		})
	}
}

// checkGenerated matches livegen's output against the test case's want.
func checkGenerated(t *testing.T, c scenario, out string, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, c.Want) {
		t.Fatalf("livegen wrote\n%s\nwant %s", out, c.Want)
	}
}

// checkRejected matches livegen's error against the test case's rejects.
func checkRejected(t *testing.T, c scenario, err error) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), c.Rejects) {
		t.Fatalf("livegen answered %v, want a rejection naming %s", err, c.Rejects)
	}
}

// TestGenerate verifies the =Generate= function works correctly.
func TestGenerate(t *testing.T) {
	runScenarios(t, "generate", func(t *testing.T, c scenario) {
		out, err := livegen(t, c.Template)
		checkGenerated(t, c, withoutDirectives(out), err)
	})
}

// TestGenerateRejects checks that livegen rejects each template with the test case's reason.
func TestGenerateRejects(t *testing.T) {
	runScenarios(t, "generate-rejects", func(t *testing.T, c scenario) {
		_, err := livegen(t, c.Template)
		checkRejected(t, c, err)
	})
}

// TestParameters checks what livegen writes to bind =phx-value= attributes to
// handler parameters.
func TestParameters(t *testing.T) {
	runScenarios(t, "parameters", func(t *testing.T, c scenario) {
		out, err := livegenWith(t, c.State, c.Template)
		checkGenerated(t, c, out, err)
	})
}

// TestParametersRejects checks that livegen rejects each binding with the test case's reason.
func TestParametersRejects(t *testing.T) {
	runScenarios(t, "parameters-rejects", func(t *testing.T, c scenario) {
		_, err := livegenWith(t, c.State, c.Template)
		checkRejected(t, c, err)
	})
}

// TestAPlainTemplateGetsNoTreeFunction checks that livegen leaves a template without live.Ctx to templ.
func TestAPlainTemplateGetsNoTreeFunction(t *testing.T) {
	out, err := livegen(t, "templ badge(n int) {\n\t<i>{ n }</i>\n}\n\ntempl p(lv live.Ctx, b *B) {\n\t<div>@badge(3)</div>\n}")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "badgeTree") || !strings.Contains(out, "func pTree(") {
		t.Fatalf("livegen wrote %s, want a tree function for p alone", out)
	}
}

// TestInliningReachesASiblingFile checks that a callee in another file of the
// directory gets its handlers inlined into the page's table. Without it livegen
// could read only the page's own file.
func TestInliningReachesASiblingFile(t *testing.T) {
	dir := t.TempDir()
	child := "package main\n\nimport \"github.com/bilus/live-templ/live\"\n\ntempl child(lv live.Ctx, c *C) {\n\t<b phx-click={ live.On(lv, c.Inc) }>x</b>\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "child.templ"), []byte(child), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := livegenIn(t, dir, "templ p(lv live.Ctx, b *B) {\n\t<div>@child(lv.WithID(\"Left\"), &b.Left)</div>\n}")
	if err != nil {
		t.Fatal(err)
	}
	if want := "\"#Left/C:Inc\": func(lv live.Ctx, _ live.Event) error {\n\t\t\tc := &b.Left\n\t\t\tc.Inc(lv.WithID(\"#Left\"))"; !strings.Contains(out, want) {
		t.Fatalf("livegen wrote %s, want %s", out, want)
	}
}

// TestInliningNestsTwoLevels checks that a component inside a component gets its
// entry under both ids, with its state as an expression over the page's state.
// Without it livegen could leave out a second level, or write an entry that
// names the state parameter of the template in between, which the entry does not
// declare.
func TestInliningNestsTwoLevels(t *testing.T) {
	out, err := livegen(t, "templ leaf(lv live.Ctx, c *L) {\n\t<b phx-click={ live.On(lv, c.Open) }>x</b>\n}\n\ntempl mid(lv live.Ctx, c *M) {\n\t<div>@leaf(lv.WithID(\"Inner\"), &c.Inner)</div>\n}\n\ntempl p(lv live.Ctx, b *B) {\n\t<div>@mid(lv.WithID(\"Left\"), &b.Left)</div>\n}")
	if err != nil {
		t.Fatal(err)
	}
	want := "\"#Left/#Inner/L:Open\": func(lv live.Ctx, _ live.Event) error {\n\t\t\tc := &(&b.Left).Inner\n\t\t\tc.Open(lv.WithID(\"#Left\").WithID(\"#Inner\"))\n\t\t\treturn nil\n\t\t},"
	if !strings.Contains(out, want) {
		t.Fatalf("livegen wrote %s, want %s", out, want)
	}
}

// TestInliningStopsAtAnUnknownCallee checks that a page with a callee missing
// from the package does not get a table, and gets =DispatchTarget= for the
// walk. Without it such a page could get an empty table, or lack the method for
// the walk.
func TestInliningStopsAtAnUnknownCallee(t *testing.T) {
	out, err := livegen(t, "templ p(lv live.Ctx, b *B) {\n\t<div>@child(lv.WithID(\"Left\"), &b.Left)</div>\n}")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "DispatchTable()") {
		t.Fatalf("livegen wrote a table for a page without reachable handlers:\n%s", out)
	}
	if !strings.Contains(out, "DispatchTarget(id string)") {
		t.Fatalf("livegen wrote no DispatchTarget:\n%s", out)
	}
}

// TestInliningStopsAtACycle checks that a template that calls itself does not
// get an inlined entry, and gets =DispatchTarget=. Without it the recursion in
// =entries= would run without end.
func TestInliningStopsAtACycle(t *testing.T) {
	out, err := livegen(t, "templ node(lv live.Ctx, n *N) {\n\t<div><b phx-click={ live.On(lv, n.Open) }>x</b>@node(lv.WithID(\"Child\"), n.Child)</div>\n}")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "Child/N:Open") || !strings.Contains(out, "DispatchTarget(id string)") {
		t.Fatalf("livegen wrote %s, want no inlined entry and a DispatchTarget", out)
	}
}

// TestOneTablePerStateType checks that two templates on one state type get one table.
func TestOneTablePerStateType(t *testing.T) {
	out, err := livegen(t, "templ cell(lv live.Ctx, c *C) {\n\t<b phx-click={ c.Inc }>+</b>\n}\n\ntempl view(lv live.Ctx, v *C) {\n\t<i phx-click={ v.Dec }>-</i>\n}")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(out, "DispatchTable() live.DispatchTable"); got != 1 {
		t.Fatalf("livegen wrote %d tables for C, want one:\n%s", got, out)
	}
}

// TestAnotherFileOwnsTheTable checks that the first file's template writes the shared table.
func TestAnotherFileOwnsTheTable(t *testing.T) {
	dir := t.TempDir()
	first := "package fixture\n\nimport \"github.com/bilus/live-templ/live\"\n\ntempl first(lv live.Ctx, c *C) {\n\t<b phx-click={ c.Inc }>+</b>\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "a.templ"), []byte(first), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := livegenIn(t, dir, "templ p(lv live.Ctx, c *C) {\n\t<i phx-click={ c.Dec }>-</i>\n}")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "DispatchTable()") {
		t.Fatalf("livegen wrote a table into p_live.go, want it in a_live.go:\n%s", out)
	}
	if err := generator.Generate(filepath.Join(dir, "a.templ")); err != nil {
		t.Fatal(err)
	}
	owner, err := os.ReadFile(filepath.Join(dir, "a_live.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(owner), `"C:Dec"`) {
		t.Fatalf("a_live.go lacks the entry of p:\n%s", owner)
	}
}

// TestFormHandlers checks livegen's entries for handlers on form fields.
func TestFormHandlers(t *testing.T) {
	runScenarios(t, "forms", func(t *testing.T, c scenario) {
		out, err := livegenBeside(t, "forms", c.Template)
		checkGenerated(t, c, out, err)
	})
}

// TestFormHandlersRejects checks that livegen rejects each form handler with the test case's reason.
func TestFormHandlersRejects(t *testing.T) {
	runScenarios(t, "forms-rejects", func(t *testing.T, c scenario) {
		_, err := livegenBeside(t, "forms", c.Template)
		checkRejected(t, c, err)
	})
}

// TestFormEntriesCompile checks the generated fill compiles against the form package.
func TestFormEntriesCompile(t *testing.T) {
	if out := compileFixture(t, "forms"); out != "" {
		t.Fatalf("the compiler said %q", out)
	}
}

// TestCompileContract compiles the fixtures and matches the compiler's messages:
// an undefined method for the one the state lacks, and for the mismatch, a string where an int is
// wanted, reported at the template's line and column. The undefined method is
// reported there too, since the event name slot names it, and again at its line
// in the dispatch table.
func TestCompileContract(t *testing.T) {
	wants := map[string][]string{}
	for _, c := range scenarios.Read[compileCase](t, "testdata/scenarios/compile.yaml") {
		wants[c.Fixture] = append(wants[c.Fixture], c.Want)
	}
	for fixture, messages := range wants {
		t.Run(fixture, func(t *testing.T) {
			out := compileFixture(t, fixture)
			for _, want := range messages {
				if !strings.Contains(out, want) {
					t.Fatalf("the compiler said %q, want %s", out, want)
				}
			}
		})
	}
}

// TestPromotedHandlerCompiles compiles the promoted fixture. Its handler =Reset=
// takes no =lv= and reaches =T= from the embedded =base=, so livegen finds the
// method on =base=, calls it without =lv=, and keys the entry =base:Reset=, the
// name =live.On= renders.
func TestPromotedHandlerCompiles(t *testing.T) {
	if out := compileFixture(t, "promoted"); out != "" {
		t.Fatalf("the compiler said %q", out)
	}
}

// TestAStockRegenerationFailsToCompile generates the forms fixture, writes its
// =_templ.go= again the way the templ command does, and checks that the build
// fails on livegen's guard. Without it the guard could vanish from one file, or
// the reference from the other, and a stock regeneration would pass unnoticed.
func TestAStockRegenerationFailsToCompile(t *testing.T) {
	dir := generateFixture(t, "forms")
	stockTemplGenerate(t, filepath.Join(dir, "p.templ"))
	if out := buildFixture(t, dir); !strings.Contains(out, "undefined: livegen_p") {
		t.Fatalf("the compiler said %q, want undefined: livegen_p", out)
	}
}
