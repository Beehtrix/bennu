// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform_test

import (
	"strings"
	"testing"

	parser "github.com/a-h/templ/parser/v2"
)

// transformCase is a row of a transform's table.
type transformCase struct{ Name, Template, Want string }

// parse parses the template as the only declaration of a file.
func parse(t *testing.T, template string) *parser.TemplateFile {
	t.Helper()
	tf, err := parser.ParseString("package p\n\n" + template + "\n")
	if err != nil {
		t.Fatal(err)
	}
	return tf
}

// format is the file as templ's formatter writes it.
func format(t *testing.T, tf *parser.TemplateFile) string {
	t.Helper()
	var b strings.Builder
	if err := tf.Write(&b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}
