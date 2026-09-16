// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package form contains types and helpers for handling web forms.
package form

import (
	"fmt"
	"net/url"
)

// Values reads a form event's payload into its keys' last values.
func Values(encoded string) (map[string]string, error) {
	form, err := url.ParseQuery(encoded)
	if err != nil {
		return nil, fmt.Errorf("event form value: %w", err)
	}
	values := make(map[string]string, len(form))
	for name, texts := range form {
		if len(texts) > 0 {
			values[name] = texts[len(texts)-1]
		}
	}
	return values, nil
}

// UnusedKey is the key the client sends for an input nobody has used.
func UnusedKey(name string) string { return "_unused_" + name }
