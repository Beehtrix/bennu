// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc_test

import (
	"testing"

	"github.com/bilus/live-templ/gosrc"
)

func TestParseRecordsMethodsByReceiverType(t *testing.T) {
	pkg, err := gosrc.Parse("testdata/pkg")
	if err != nil {
		t.Fatal(err)
	}
	th, ok := pkg.Type("Thermostat")
	if !ok {
		t.Fatal("Thermostat not found")
	}
	set, ok := th.Method("Set")
	if !ok {
		t.Fatal("Set not found on Thermostat")
	}
	want := []gosrc.Param{{Name: "lv", Type: "Ctx"}, {Name: "degrees", Type: "int"}}
	if len(set.Params) != len(want) || set.Params[0] != want[0] || set.Params[1] != want[1] {
		t.Fatalf("Set has parameters %v, want %v", set.Params, want)
	}
	if _, ok := th.Method("Read"); !ok {
		t.Fatal("Read, declared on the value receiver, not found on Thermostat")
	}
	if _, ok := th.Method("TestOnly"); ok {
		t.Fatal("a method from a test file was recorded")
	}
	if _, ok := pkg.Type("List"); ok {
		t.Fatal("a generic receiver was recorded")
	}
	if _, ok := pkg.Type("helper"); ok {
		t.Fatal("a function without a receiver was recorded as a type")
	}
	if _, ok := pkg.Type("Missing"); ok {
		t.Fatal("an undeclared type was found")
	}
}

func TestParseParams(t *testing.T) {
	tests := []struct {
		list string
		want []gosrc.Param
	}{
		{"lv Ctx, c *counter", []gosrc.Param{{Name: "lv", Type: "Ctx"}, {Name: "c", Type: "*counter"}}},
		{"a, b int", []gosrc.Param{{Name: "a", Type: "int"}, {Name: "b", Type: "int"}}},
		{"", nil},
	}
	for _, tc := range tests {
		got, err := gosrc.ParseParams(tc.list)
		if err != nil {
			t.Fatalf("ParseParams(%q): %v", tc.list, err)
		}
		if len(got) != len(tc.want) {
			t.Fatalf("ParseParams(%q) = %v, want %v", tc.list, got, tc.want)
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Fatalf("ParseParams(%q) = %v, want %v", tc.list, got, tc.want)
			}
		}
	}
	if _, err := gosrc.ParseParams("lv Ctx, c"); err == nil {
		t.Fatal("a parameter without a type was accepted")
	}
}

func TestTypeNameStripsThePointer(t *testing.T) {
	if got := (gosrc.Param{Type: "*counter"}).TypeName(); got != "counter" {
		t.Fatalf("TypeName of *counter = %q", got)
	}
	if got := (gosrc.Param{Type: "pkg.Ctx"}).TypeName(); got != "pkg.Ctx" {
		t.Fatalf("TypeName of pkg.Ctx = %q", got)
	}
}
