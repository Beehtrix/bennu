// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package scenarios reads the tables the book tangles for tests.
package scenarios

import (
	"os"
	"testing"

	"gopkg.in/yaml.v3"
)

// Read is the rows of the table tangled to path.
func Read[T any](t testing.TB, path string) []T {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var rows []T
	if err := yaml.Unmarshal(src, &rows); err != nil {
		t.Fatal(err)
	}
	return rows
}
