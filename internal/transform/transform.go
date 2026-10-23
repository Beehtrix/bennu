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

// RewriteFn is a transform: it rewrites a parsed template file in place.
type RewriteFn func(tf *parser.TemplateFile, pkg gosrc.Package, structs formstruct.Structs) error

// named prefixes a transform's error with the transform's name.
func named(transform string, err error) error {
	if err != nil {
		return fmt.Errorf("transform %s: %w", transform, err)
	}
	return nil
}

// Default returns the transforms in the order the bennu CLI applies them.
func Default() []RewriteFn {
	return []RewriteFn{Sugar, Keys, CheckboxHiddenInput, RadioHiddenInput, ImportForm, ImportLivegen}
}

// formPkgName is the transforms' name for the form package in a template.
const formPkgName = "_form"

// formPkgNamed matches formPkgName before a selector's dot.
var formPkgNamed = regexp.MustCompile(`\b` + formPkgName + `\.`)

// ImportForm imports the form package as _form into a transformed file that names it.
func ImportForm(tf *parser.TemplateFile, _ gosrc.Package, _ formstruct.Structs) error {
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

// ImportLivegen imports the livegen package into a transformed file that names it.
func ImportLivegen(tf *parser.TemplateFile, _ gosrc.Package, _ formstruct.Structs) error {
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
