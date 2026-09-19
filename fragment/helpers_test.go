// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package fragment_test

import (
	"strings"
	"testing"

	"github.com/bilus/live-templ/fragment"
)

// fragmentF is the template as the fragment f, under a header of its own.
func fragmentF(t *testing.T, template string) fragment.Fragment {
	t.Helper()
	file, err := fragment.Parse("test.src", []byte("/// f is under test.\n"+template+"\n"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := file.Fragment("f")
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// errorOf is the error of parsing a file, or of a lookup in it.
func errorOf(src, name string) error {
	file, err := fragment.Parse("test.src", []byte(src+"\n"))
	if err != nil {
		return err
	}
	_, err = file.Fragment(name)
	return err
}

// argsFor reads a cell with comma-separated name=value pairs.
func argsFor(cell string) fragment.Args {
	args := fragment.Args{}
	for _, pair := range strings.Split(cell, ",") {
		if name, text, ok := strings.Cut(pair, "="); ok {
			args[strings.TrimSpace(name)] = text
		}
	}
	return args
}
