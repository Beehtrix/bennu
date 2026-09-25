// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package transform rewrites parsed templates before livegen generates code.
package transform

import (
	"fmt"

	parser "github.com/a-h/templ/parser/v2"
)

// RewriteFn rewrites a parsed template file in place.
type RewriteFn func(tf *parser.TemplateFile) error

// Transform is one named rewrite of a template before generation.
type Transform struct {
	name      string
	rewriteFn RewriteFn
}

func newTransform(name string, rewriteFn RewriteFn) Transform {
	return Transform{name: name, rewriteFn: rewriteFn}
}

// Apply rewrites the file, and names the transform in an error.
func (t Transform) Apply(tf *parser.TemplateFile) error {
	if err := t.rewriteFn(tf); err != nil {
		return fmt.Errorf("transform %s: %w", t.name, err)
	}
	return nil
}

// Pipeline returns every transform, in the order ApplyAll applies them.
func Pipeline() []Transform {
	return []Transform{Sugar(), CheckboxHiddenInput()}
}

// ApplyAll applies every transform in the pipeline to the file.
func ApplyAll(tf *parser.TemplateFile) error {
	for _, t := range Pipeline() {
		if err := t.Apply(tf); err != nil {
			return err
		}
	}
	return nil
}
