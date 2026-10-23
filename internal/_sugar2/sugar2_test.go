package sugar2

import (
	"slices"
	"strings"
	"testing"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/srcmatch"
	"github.com/bilus/bennu/internal/testcases"
)

// rows lists the sugar spec rows the sketch covers.
var rows = []string{
	"a handler gains lv",
	"lv by another name",
	"a call without arguments is the method",
	"a phx-value attribute stays as written",
	"a template without lv stays as written",
}

type specRow struct{ Name, State, Template, Want string }

// TestSugar runs the covered rows of the sugar spec through the sketch.
func TestSugar(t *testing.T) {
	cases := testcases.Read[specRow](t, "../transform/testdata/testcases/sugar.yaml")
	t.Logf("%d of %d sugar rows covered", len(rows), len(cases))
	for _, name := range rows {
		i := slices.IndexFunc(cases, func(c specRow) bool { return c.Name == name })
		if i < 0 {
			t.Fatalf("no spec row %q", name)
		}
		c := cases[i]
		t.Run(name, func(t *testing.T) {
			tf, err := parser.ParseString(wrap(c.Template))
			if err != nil {
				t.Fatal(err)
			}
			if err := Sugar(tf, gosrc.Package{}, formstruct.Structs{}); err != nil {
				t.Fatal(err)
			}
			var b strings.Builder
			if err := tf.Write(&b); err != nil {
				t.Fatal(err)
			}
			if _, err := srcmatch.Match(wrap(c.Want), b.String()); err != nil {
				t.Errorf("%v\ntransformed to\n%s\nwant\n%s", err, b.String(), c.Want)
			}
		})
	}
}

// wrap puts a template, or a want, in a file of package p that imports bennu.
func wrap(template string) string {
	return "package p\n\n" + template + "\n\nimport \"github.com/bilus/bennu\"\n"
}
