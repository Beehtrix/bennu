// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package fragment_test

import (
	"strings"
	"testing"

	"github.com/bilus/live-templ/fragment"
	"github.com/bilus/live-templ/internal/scenarios"
)

// | name                                               | fragment                             | expectedParams |
// |----------------------------------------------------+--------------------------------------+----------------|
// | a parameter used twice is listed once              | ~g(_x, _x)~                            | _x             |
// | a parameter's name in a string is not a parameter  | ~g("_x", _y)~                          | _y             |
// | a parameter's name in a comment is not a parameter | ~// _x is no parameter.\nfunc _y() {}~ | _y             |
// | the blank identifier is not a parameter            | ~func() { _ = _x }~                    | _x             |
// | an underscore before a digit is not a parameter    | ~g(_1, _x)~                            | _x             |
// | a name with an underscore inside is no parameter   | ~g(my_x, _x)~                          | _x             |
func TestParseFindsTheParams(t *testing.T) {
	type testCase struct{ Description, Fragment, ExpectedParams string }
	for _, c := range scenarios.Read[testCase](t, "testdata/scenarios/params.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			if got := strings.Join(fragmentF(t, c.Fragment).ParamNames(), " "); got != c.ExpectedParams {
				t.Errorf("params %q, want %q", got, c.ExpectedParams)
			}
		})
	}
}

// TestRenderToWritesTheTemplate checks that RenderTo writes what Render returns.
func TestRenderToWritesTheTemplate(t *testing.T) {
	f := fragmentF(t, "_ctx.WithID(_id)")
	args := fragment.Args{"_ctx": "lv", "_id": `"Form"`}
	var out strings.Builder
	if err := f.RenderTo(&out, args); err != nil {
		t.Fatal(err)
	}
	want, err := f.Render(args)
	if err != nil {
		t.Fatal(err)
	}
	if out.String() != want {
		t.Fatalf("RenderTo wrote %q, Render returned %q", out.String(), want)
	}
}

func TestRenderReplacesEachParam(t *testing.T) {
	type testCase struct{ Description, Fragment, Args, ExpectedText string }
	for _, c := range scenarios.Read[testCase](t, "testdata/scenarios/render.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			got, err := fragmentF(t, c.Fragment).Render(argsFor(c.Args))
			if err != nil {
				t.Fatal(err)
			}
			if got != c.ExpectedText {
				t.Errorf("rendered to\n%s\nwant\n%s", got, c.ExpectedText)
			}
		})
	}
}

// | description                                    | fragment  | args       | expectedError      |
// |------------------------------------------------+-----------+------------+--------------------|
// | a parameter without an argument                | ~g(_x, _y)~ | ~_x=1~       | no argument for _y |
// | an argument for a name that is not a parameter | ~g(_x)~     | ~_x=1, _z=2~ | no parameter _z    |
func TestRenderRejects(t *testing.T) {
	type testCase struct{ Description, Fragment, Args, ExpectedError string }
	for _, c := range scenarios.Read[testCase](t, "testdata/scenarios/render-rejects.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			_, err := fragmentF(t, c.Fragment).Render(argsFor(c.Args))
			if err == nil || !strings.Contains(err.Error(), c.ExpectedError) {
				t.Fatalf("Render answered %v, want a rejection naming %q", err, c.ExpectedError)
			}
		})
	}
}
