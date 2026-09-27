// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package templsrc_test

import (
	"strings"
	"testing"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/live-templ/internal/testcases"
	"github.com/bilus/live-templ/templsrc"
)

// parseFile parses templates as a templ file of package p, with live imported.
func parseFile(t *testing.T, templates string) *parser.TemplateFile {
	t.Helper()
	tf, err := parser.ParseString("package p\n\nimport \"github.com/bilus/live-templ/live\"\n\n" + templates)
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
