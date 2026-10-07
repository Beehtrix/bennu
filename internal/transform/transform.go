// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package transform rewrites parsed templates before the bennu CLI generates code.
package transform

import (
	"fmt"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/gosrc"
)

// RewriteFn rewrites a parsed template file in place.
type RewriteFn func(tf *parser.TemplateFile, pkg gosrc.Package) error

// Transform is one named rewrite of a template before generation.
type Transform struct {
	name      string
	rewriteFn RewriteFn
}

func newTransform(name string, rewriteFn RewriteFn) Transform {
	return Transform{name: name, rewriteFn: rewriteFn}
}

// apply rewrites the file, and names the transform in an error.
func (t Transform) apply(tf *parser.TemplateFile, pkg gosrc.Package) error {
	if err := t.rewriteFn(tf, pkg); err != nil {
		return fmt.Errorf("transform %s: %w", t.name, err)
	}
	return nil
}

// pipeline returns every transform, in the order ApplyAll applies them.
func pipeline() []Transform {
	return []Transform{sugar(), keys(), checkboxHiddenInput(), radioHiddenInput()}
}

// ApplyAll applies every transform in the pipeline to the file.
func ApplyAll(tf *parser.TemplateFile, pkg gosrc.Package) error {
	for _, t := range pipeline() {
		if err := t.apply(tf, pkg); err != nil {
			return err
		}
	}
	return nil
}
