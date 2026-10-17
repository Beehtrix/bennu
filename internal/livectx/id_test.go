// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livectx_test

import (
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/livectx"
	"github.com/bilus/bennu/internal/testcases"
)

func TestParseIDRejects(t *testing.T) {
	type testCase struct{ Description, Text, ExpectedError string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/id-rejects.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			_, err := livectx.ParseID(c.Text)
			if err == nil || !strings.Contains(err.Error(), c.ExpectedError) {
				t.Fatalf("ParseID answered %v, want a rejection naming %q", err, c.ExpectedError)
			}
		})
	}
}
