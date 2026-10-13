// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package forminfo_test

import (
	"testing"

	"github.com/bilus/bennu/internal/forminfo"
)

// TestParseTags reads the three keys, and an absent key as empty.
func TestParseTags(t *testing.T) {
	tags := forminfo.ParseTags(`form:"colors[]" value:"red" validate:"required"`)
	if tags.InputName != "colors[]" || tags.Value != "red" || tags.Rules != "required" {
		t.Fatalf("ParseTags gave %+v", tags)
	}
	if bare := forminfo.ParseTags(`json:"x"`); bare != (forminfo.Tags{}) {
		t.Fatalf("ParseTags read %+v from a tag without the keys", bare)
	}
}

// TestIsList marks an input name ending in [] alone.
func TestIsList(t *testing.T) {
	if !forminfo.ParseTags(`form:"colors[]"`).IsList() || forminfo.ParseTags(`form:"color"`).IsList() {
		t.Fatal("IsList misreads the [] suffix")
	}
}
