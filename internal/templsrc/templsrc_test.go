// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package templsrc_test

import (
	"strings"
	"testing"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/templsrc"
	"github.com/bilus/bennu/internal/testcases"
)

// parseFile parses templates as a templ file of package p, with bennu imported.
func parseFile(t *testing.T, templates string) *parser.TemplateFile {
	t.Helper()
	tf, err := parser.ParseString("package p\n\nimport \"github.com/bilus/bennu\"\n\n" + templates)
	if err != nil {
		t.Fatal(err)
	}
	return tf
}

// templateNode returns the node of a template with the signature and an empty body.
func templateNode(t *testing.T, signature string) *parser.HTMLTemplate {
	t.Helper()
	for _, n := range parseFile(t, "templ "+signature+" {\n}\n").Nodes {
		if node, ok := n.(*parser.HTMLTemplate); ok {
			return node
		}
	}
	t.Fatal("the file has no template")
	return nil
}

// TestParseTemplate checks the lv and state of each signature, or the rejection.
func TestParseTemplate(t *testing.T) {
	type testCase struct{ Description, Signature, Lv, State, ExpectedError string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/parse-template.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			tmpl, err := templsrc.ParseTemplate(templateNode(t, c.Signature))
			if err == nil {
				if lv, _ := tmpl.Lv(); lv != c.Lv {
					t.Errorf("Lv = %q, want %q", lv, c.Lv)
				}
				state, stateErr := tmpl.State()
				if stateErr == nil && state.String() != c.State {
					t.Errorf("State = %q, want %q", state.String(), c.State)
				}
				err = stateErr
			}
			if c.ExpectedError == "" && err != nil {
				t.Fatal(err)
			}
			if c.ExpectedError != "" && (err == nil || !strings.Contains(err.Error(), c.ExpectedError)) {
				t.Fatalf("templsrc answered %v, want a rejection naming %q", err, c.ExpectedError)
			}
		})
	}
}

// TestElementsEntersLoopsWhenAsked checks the elements a walk reaches, in order.
func TestElementsEntersLoopsWhenAsked(t *testing.T) {
	var tmpl *parser.HTMLTemplate
	for _, n := range parseFile(t, "templ p(xs []string, ok bool) {\n\t<a></a>\n\tif ok {\n\t\t<b></b>\n\t}\n\tfor _, x := range xs {\n\t\t<i>{ x }</i>\n\t}\n}\n").Nodes {
		if node, ok := n.(*parser.HTMLTemplate); ok {
			tmpl = node
		}
	}
	for _, c := range []struct {
		loops bool
		want  string
	}{{true, "a b i"}, {false, "a b"}} {
		var names []string
		templsrc.Elements(tmpl.Children, c.loops, func(e *parser.Element) { names = append(names, e.Name) })
		if got := strings.Join(names, " "); got != c.want {
			t.Errorf("loops %v reached %q, want %q", c.loops, got, c.want)
		}
	}
}
