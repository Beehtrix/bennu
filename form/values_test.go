// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package form_test

import (
	"testing"

	"github.com/bilus/live-templ/form"
)

// TestValuesKeepsTheLastValueOfEachKey checks the decoder keeps markers, hidden inputs and
// each key's last value.
func TestValuesKeepsTheLastValueOfEachKey(t *testing.T) {
	values, err := form.Values("agree=false&agree=on&_unused_age=&_csrf_token=x")
	if err != nil {
		t.Fatal(err)
	}
	if values["agree"] != "on" || values["_csrf_token"] != "x" {
		t.Fatalf("values %v", values)
	}
	if _, marked := values[form.UnusedKey("age")]; !marked {
		t.Fatalf("the unused marker is missing from %v", values)
	}
}
