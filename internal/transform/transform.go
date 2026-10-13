// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package transform rewrites parsed templates before the bennu CLI generates code.
package transform

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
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
func pipeline(structs formstruct.Structs) []Transform {
	return []Transform{sugar(structs), keys(), checkboxHiddenInput(), radioHiddenInput()}
}

// ApplyAll runs the pipeline on the file, then imports form and livegen as needed.
func ApplyAll(tf *parser.TemplateFile, pkg gosrc.Package, structs formstruct.Structs) error {
	for _, t := range pipeline(structs) {
		if err := t.apply(tf, pkg); err != nil {
			return err
		}
	}
	if err := importForm(tf); err != nil {
		return err
	}
	return importLivegen(tf)
}

// formPkgName is the transforms' name for the form package in a template.
const formPkgName = "_form"

// formPkgNamed matches formPkgName before a selector's dot.
var formPkgNamed = regexp.MustCompile(`\b` + formPkgName + `\.`)

// importForm imports the form package as _form into a transformed file that names it.
func importForm(tf *parser.TemplateFile) error {
	var b bytes.Buffer
	if err := tf.Write(&b); err != nil {
		return fmt.Errorf("write the transformed template: %w", err)
	}
	if !formPkgNamed.MatchString(b.String()) {
		return nil
	}
	imports, err := templsrc.Imports(tf)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(imports, func(imp gosrc.Import) bool { return imp.Path == formstruct.ImportPath && imp.Alias == formPkgName }) {
		return nil
	}
	imp := &parser.TemplateFileGoExpression{Expression: parser.Expression{Value: fmt.Sprintf("import %s %q", formPkgName, formstruct.ImportPath)}}
	tf.Nodes = append([]parser.TemplateFileNode{imp}, tf.Nodes...)
	return nil
}

// importLivegen imports the livegen package into a transformed file that names it.
func importLivegen(tf *parser.TemplateFile) error {
	var b bytes.Buffer
	if err := tf.Write(&b); err != nil {
		return fmt.Errorf("write the transformed template: %w", err)
	}
	if !templsrc.NamesLivegen(b.String()) {
		return nil
	}
	imports, err := templsrc.Imports(tf)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(imports, func(imp gosrc.Import) bool { return imp.Path == templsrc.LivegenPkgPath }) {
		return nil
	}
	imp := &parser.TemplateFileGoExpression{Expression: parser.Expression{Value: fmt.Sprintf("import %q", templsrc.LivegenPkgPath)}}
	tf.Nodes = append([]parser.TemplateFileNode{imp}, tf.Nodes...)
	return nil
}
