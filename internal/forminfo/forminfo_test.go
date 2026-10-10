// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package forminfo_test

import (
	"go/token"
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/forminfo"
	"github.com/bilus/bennu/internal/testcases"
)

// TestCheckField checks each test case's field alone against the rules.
func TestCheckField(t *testing.T) {
	type fieldCase struct {
		Name    string
		Field   string
		Type    string
		Input   string
		Value   string
		Rejects string
	}
	for _, c := range testcases.Read[fieldCase](t, "testdata/testcases/check-field.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			f := forminfo.NewField(c.Field, token.IsExported(c.Field), c.Type, shapeOf(c.Type), c.Input, c.Value)
			err := forminfo.Check("profile", []forminfo.Field{f})
			switch {
			case c.Rejects == "" && err != nil:
				t.Fatalf("Check rejected the field: %v", err)
			case c.Rejects != "" && (err == nil || !strings.Contains(err.Error(), c.Rejects)):
				t.Fatalf("Check answered %v, want a rejection naming %q", err, c.Rejects)
			}
		})
	}
}

// shapeOf reads a test case's type as written: a type name, maybe after * or [].
func shapeOf(typ string) forminfo.Shape {
	if rest, ok := strings.CutPrefix(typ, "*"); ok {
		return forminfo.NewShape(rest, true, false)
	}
	if rest, ok := strings.CutPrefix(typ, "[]"); ok {
		return forminfo.NewShape(rest, false, true)
	}
	return forminfo.NewShape(typ, false, false)
}

// TestCheckRejectsANameReadTwoWays checks a [] name read into a slice and into bools.
func TestCheckRejectsANameReadTwoWays(t *testing.T) {
	fields := []forminfo.Field{
		forminfo.NewField("Colors", true, "[]string", forminfo.NewShape("string", false, true), "finish[]", ""),
		forminfo.NewField("Gloss", true, "bool", forminfo.NewShape("bool", false, false), "finish[]", "gloss"),
	}
	if err := forminfo.Check("profile", fields); err == nil || !strings.Contains(err.Error(), "both into a slice and into bools") {
		t.Fatalf("Check answered %v, want a rejection of finish[]", err)
	}
}
