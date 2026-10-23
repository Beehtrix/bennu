// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform_test

import (
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/transform"
)

// TestKeys checks the keys transform's output for each spec row.
func TestKeys(t *testing.T) {
	matchCases(t, "testdata/testcases/keys.yaml", transform.Keys)
}

// TestKeysRejects checks the keys transform's rejection of each spec row.
func TestKeysRejects(t *testing.T) {
	rejectCases(t, "testdata/testcases/keys-rejects.yaml", transform.Keys)
}

// TestKeysRejectsAStreamLoopOutsideAContainer checks the scan-based rejection of a stream ranged like a list.
func TestKeysRejectsAStreamLoopOutsideAContainer(t *testing.T) {
	pkg, structs := packageOf(t, "type T struct{ Users *stream.Stream[User] }\ntype User struct{ Name string }")
	tf := parse(t, "templ p(lv bennu.Ctx, t *T) {\n\tfor id, u := range t.Users.Items() {\n\t\t<tr key={ id }>{ u.Name }</tr>\n\t}\n}")
	err := transform.Keys(tf, pkg, structs)
	if err == nil || !strings.Contains(err.Error(), "the one child of an element") {
		t.Fatalf("Keys answered %v, want a rejection of a stream loop outside a container", err)
	}
}
