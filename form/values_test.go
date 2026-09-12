// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package form_test

import (
	"testing"

	"github.com/bilus/live-templ/form"
)

// TestValuesKeepsTheFirstValueOfEachKey checks the decoder keeps markers and
// hidden inputs.
func TestValuesKeepsTheFirstValueOfEachKey(t *testing.T) {
	values, err := form.Values("name=Ada&name=Bob&_unused_age=&_csrf_token=x")
	if err != nil {
		t.Fatal(err)
	}
	if values["name"] != "Ada" || values["_csrf_token"] != "x" {
		t.Fatalf("values %v", values)
	}
	if _, marked := values[form.UnusedKey("age")]; !marked {
		t.Fatalf("the unused marker is missing from %v", values)
	}
}
