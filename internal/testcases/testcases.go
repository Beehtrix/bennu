// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package testcases reads test cases from the YAML files of the tangle.
package testcases

import (
	"os"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// Read returns the test cases of the YAML file at path.
func Read[T any](t testing.TB, path string) []T {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(src, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Kind == 0 {
		return nil
	}
	lowerKeys(&doc)
	var cases []T
	if err := doc.Decode(&cases); err != nil {
		t.Fatal(err)
	}
	return cases
}

// lowerKeys lowercases every key, which is how yaml matches a field's name.
func lowerKeys(n *yaml.Node) {
	if n.Kind == yaml.MappingNode {
		for i := 0; i < len(n.Content); i += 2 {
			n.Content[i].Value = strings.ToLower(n.Content[i].Value)
		}
	}
	for _, c := range n.Content {
		lowerKeys(c)
	}
}
