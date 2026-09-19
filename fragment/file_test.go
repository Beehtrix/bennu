// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package fragment_test

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/bilus/live-templ/fragment"
	"github.com/bilus/live-templ/internal/scenarios"
)

func TestParseReadsTheExample(t *testing.T) {
	src, err := os.ReadFile("testdata/example.src")
	if err != nil {
		t.Fatal(err)
	}
	file, err := fragment.Parse("example.src", src)
	if err != nil {
		t.Fatal(err)
	}
	type testCase struct{ Description, FragmentName, ExpectedParams, ExpectedText string }
	for _, c := range scenarios.Read[testCase](t, "testdata/scenarios/parse.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			f, err := file.Fragment(c.FragmentName)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(f.ParamNames(), " "); got != c.ExpectedParams {
				t.Errorf("params %q, want %q", got, c.ExpectedParams)
			}
			if got := f.Text(); got != c.ExpectedText {
				t.Errorf("template\n%s\nwant\n%s", got, c.ExpectedText)
			}
		})
	}
}

func TestParseCutsTheFileAtItsHeaders(t *testing.T) {
	type testCase struct{ Description, Fragment, FragmentName, ExpectedText string }
	for _, c := range scenarios.Read[testCase](t, "testdata/scenarios/headers.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			file, err := fragment.Parse("test.src", []byte(c.Fragment+"\n"))
			if err != nil {
				t.Fatal(err)
			}
			f, err := file.Fragment(c.FragmentName)
			if err != nil {
				t.Fatal(err)
			}
			if got := f.Text(); got != c.ExpectedText {
				t.Errorf("template\n%s\nwant\n%s", got, c.ExpectedText)
			}
		})
	}
}

func TestFileErrors(t *testing.T) {
	type testCase struct{ Description, Fragment, FragmentName, ExpectedError string }
	for _, c := range scenarios.Read[testCase](t, "testdata/scenarios/errors.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			err := errorOf(c.Fragment, c.FragmentName)
			if err == nil {
				t.Fatalf("no error, want one matching %q", c.ExpectedError)
			}
			if !regexp.MustCompile(c.ExpectedError).MatchString(err.Error()) {
				t.Errorf("error %q, want one matching %q", err, c.ExpectedError)
			}
		})
	}
}

// TestMustFragmentPanicsWithoutOne checks that a name the file does not carry panics.
func TestMustFragmentPanicsWithoutOne(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("MustFragment returned for a name the file does not carry")
		}
	}()
	file, err := fragment.Parse("test.src", []byte("/// f is one.\n_a\n"))
	if err != nil {
		t.Fatal(err)
	}
	file.MustFragment("g")
}
