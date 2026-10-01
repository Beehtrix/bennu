// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bilus/live-templ/generator"
	"github.com/bilus/live-templ/internal/testcases"
)

// TestMarkupParser checks livegen's tree for each body, or its rejection.
func TestMarkupParser(t *testing.T) {
	type testCase struct{ Name, Body, Statics, Slots, Rejects string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/markup-parser.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			out, err := livegen(t, "templ p(lv live.Ctx, s, a, b string, xs []string) {\n\t"+c.Body+"\n}")
			if c.Rejects != "" {
				if err == nil || !strings.Contains(err.Error(), c.Rejects) {
					t.Fatalf("livegen answered %v, want a rejection naming %s", err, c.Rejects)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var want strings.Builder
			want.WriteString("\tt_qd1 := tree.New(pTreeStatics[0])\n")
			if c.Slots != "" {
				for i, expr := range strings.Split(c.Slots, ", ") {
					fmt.Fprintf(&want, "\tt_qd1.Set(%d, tree.Text(%s))\n", i, expr)
				}
			}
			statics := fmt.Sprintf("var pTreeStatics = [][]string{\n\t{%s},\n", c.Statics)
			if out := withoutDirectives(out); !strings.Contains(out, want.String()) || !strings.Contains(out, statics) {
				t.Fatalf("livegen wrote\n%s\nwant\n%s\nand\n%s", out, want.String(), statics)
			}
		})
	}
}

// checkGenerated matches livegen's output against the test case's want.
func checkGenerated(t *testing.T, c livegenCase, out string, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, c.Want) {
		t.Fatalf("livegen wrote\n%s\nwant %s", out, c.Want)
	}
}

// checkRejected matches livegen's error against the test case's rejects.
func checkRejected(t *testing.T, c livegenCase, err error) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), c.Rejects) {
		t.Fatalf("livegen answered %v, want a rejection naming %s", err, c.Rejects)
	}
}

// TestGenerate checks the generated file of each test case against its want.
func TestGenerate(t *testing.T) {
	runTestCases(t, "generate", func(t *testing.T, c livegenCase) {
		out, err := livegen(t, c.Template)
		checkGenerated(t, c, withoutDirectives(out), err)
	})
}

// TestGenerateRejects checks that livegen rejects each template with the test case's reason.
func TestGenerateRejects(t *testing.T) {
	runTestCases(t, "generate-rejects", func(t *testing.T, c livegenCase) {
		_, err := livegen(t, c.Template)
		checkRejected(t, c, err)
	})
}

// TestDirectivesUseBaseNames checks that directives name p.templ and
// p_live.go without a directory. It changes into a temporary directory and
// generates sub/p.templ there, matching the relative paths that make tangle
// supplies from the repository root.
func TestDirectivesUseBaseNames(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "sub", "p.templ"), "package fixture\n\nimport \"github.com/bilus/live-templ/live\"\n\ntempl p(lv live.Ctx, s string) {\n\t<b>{ s }</b>\n}\n")
	t.Chdir(dir)
	if err := generator.Generate(filepath.Join("sub", "p.templ")); err != nil {
		t.Fatal(err)
	}
	out := readFile(t, filepath.Join("sub", "p_live.go"))
	if strings.Contains(out, "line sub") || !strings.Contains(out, "/*line p.templ:") || !strings.Contains(out, "/*line p_live.go:") {
		t.Fatalf("the directives name the files by more than their base names:\n%s", out)
	}
}

// TestParameters checks what livegen writes to bind phx-value attributes to handler parameters.
func TestParameters(t *testing.T) {
	runTestCases(t, "parameters", func(t *testing.T, c livegenCase) {
		out, err := livegenWith(t, c.State, c.Template)
		checkGenerated(t, c, out, err)
	})
}

// TestParametersRejects checks that livegen rejects each binding with the test case's reason.
func TestParametersRejects(t *testing.T) {
	runTestCases(t, "parameters-rejects", func(t *testing.T, c livegenCase) {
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

// TestABrokenSiblingFailsThePage checks that the error names the sibling that does not parse.
func TestABrokenSiblingFailsThePage(t *testing.T) {
	dir := t.TempDir()
	broken := "package fixture\n\ntempl broken() {\n\t<div>\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "broken.templ"), []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := livegenIn(t, dir, "templ p(lv live.Ctx, b *B) {\n\t<div>x</div>\n}")
	if err == nil || !strings.Contains(err.Error(), "broken.templ") {
		t.Fatalf("livegen answered %v, want a rejection naming broken.templ", err)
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
	runTestCases(t, "forms", func(t *testing.T, c livegenCase) {
		out, err := livegenBeside(t, "forms", c.Template)
		checkGenerated(t, c, out, err)
	})
}

// TestFormHandlersRejects checks that livegen rejects each form handler with the test case's reason.
func TestFormHandlersRejects(t *testing.T) {
	runTestCases(t, "forms-rejects", func(t *testing.T, c livegenCase) {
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

// TestCompileContract compiles each fixture and matches the compiler's messages.
func TestCompileContract(t *testing.T) {
	wants := map[string][]string{}
	for _, c := range testcases.Read[compileCase](t, "testdata/testcases/compile.yaml") {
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

// TestDeclaredNameCompiles checks that the names fixture compiles with its
// call to helpers.Shout. The function belongs to fixture/lib, which declares
// package helpers, so the generated file must retain that import under its
// declared name.
func TestDeclaredNameCompiles(t *testing.T) {
	if out := compileFixture(t, "names"); out != "" {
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
