// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform_test

import (
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/testcases"
	"github.com/bilus/bennu/internal/transform"
)

// TestKeys checks that the template of each test case transforms to its wanted template.
func TestKeys(t *testing.T) {
	for _, c := range testcases.Read[transformCase](t, "testdata/testcases/keys.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			tf := parse(t, c.Template)
			if err := transform.ApplyAll(tf, gosrc.Package{}, formstruct.Structs{}); err != nil {
				t.Fatal(err)
			}
			if got, want := format(t, tf), format(t, parse(t, c.Want)); got != want {
				t.Errorf("transformed to\n%s\nwant\n%s", got, want)
			}
		})
	}
}

// TestKeysRejects checks that the loop of each test case fails with the expected error.
func TestKeysRejects(t *testing.T) {
	type testCase struct{ Name, Template, ExpectedError string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/keys-rejects.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			err := transform.ApplyAll(parse(t, c.Template), gosrc.Package{}, formstruct.Structs{})
			if err == nil || !strings.Contains(err.Error(), c.ExpectedError) {
				t.Fatalf("Keys answered %v, want a rejection naming %q", err, c.ExpectedError)
			}
		})
	}
}

// TestKeysRejectsAStreamLoopOutsideAContainer checks the scan-based rejection of a stream ranged like a list.
func TestKeysRejectsAStreamLoopOutsideAContainer(t *testing.T) {
	pkg, structs := packageOf(t, "type T struct{ Users *stream.Stream[User] }\ntype User struct{ Name string }")
	tf := parse(t, "templ p(lv bennu.Ctx, t *T) {\n\tfor id, u := range t.Users.Items() {\n\t\t<tr key={ id }>{ u.Name }</tr>\n\t}\n}")
	err := transform.ApplyAll(tf, pkg, structs)
	if err == nil || !strings.Contains(err.Error(), "the one child of an element") {
		t.Fatalf("Keys answered %v, want a rejection of a stream loop outside a container", err)
	}
}
