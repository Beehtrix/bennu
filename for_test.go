// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package bennu_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/bilus/bennu/form"
	"github.com/bilus/bennu/livegen"
)

// The event of a generated entry is the values Decode reads.
var _ form.Values = livegen.Event{}

// TestBennuImportsNoForm checks the root package's dependencies leave out form.
func TestBennuImportsNoForm(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command on the path")
	}
	out, err := exec.CommandContext(t.Context(), "go", "list", "-deps", ".").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range strings.Fields(string(out)) {
		if path == "github.com/bilus/bennu/form" {
			t.Fatal("the root package imports form, so every app links its validator")
		}
	}
}
