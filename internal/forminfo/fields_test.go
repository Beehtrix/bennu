// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package forminfo_test

import (
	"testing"

	"github.com/bilus/bennu/internal/forminfo"
)

// TestByName finds a tagged field by its Go name, and reports a missing one.
func TestByName(t *testing.T) {
	fields := forminfo.Fields{
		forminfo.NewField(0, "Name", typeOf(t, "string"), forminfo.ParseTags(`form:"name"`)),
	}
	if f, ok := fields.ByName("Name"); !ok || f.InputName != "name" {
		t.Fatalf("ByName gave %+v, %v", f, ok)
	}
	if _, ok := fields.ByName("Age"); ok {
		t.Fatal("ByName found a field without a tag")
	}
}

// TestByInputName lists every field of a list input, and none for an unknown name.
func TestByInputName(t *testing.T) {
	fields := forminfo.Fields{
		forminfo.NewField(0, "Name", typeOf(t, "string"), forminfo.ParseTags(`form:"name"`)),
		forminfo.NewField(1, "Red", typeOf(t, "bool"), forminfo.ParseTags(`form:"colors[]" value:"red"`)),
		forminfo.NewField(2, "Blue", typeOf(t, "bool"), forminfo.ParseTags(`form:"colors[]" value:"blue"`)),
	}
	if got := fields.ByInputName("colors[]"); len(got) != 2 || got[0].Name != "Red" || got[1].Name != "Blue" {
		t.Fatalf("ByInputName gave %v", got)
	}
	if got := fields.ByInputName("size"); len(got) != 0 {
		t.Fatalf("ByInputName found %v for an unknown name", got)
	}
}
