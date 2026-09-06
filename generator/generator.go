// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package generator writes the Go files behind a .templ file.
package generator

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"

	"github.com/a-h/templ"
	templgen "github.com/a-h/templ/generator"
	parser "github.com/a-h/templ/parser/v2"
)

// Generate writes the generated Go files in the same directory as the template.
func Generate(templatePath string) error {
	tf, err := parser.Parse(templatePath)
	if err != nil {
		return err
	}
	templSrc, err := runTemplGenerator(tf, templatePath)
	if err != nil {
		return err
	}
	if err := os.WriteFile(outputName(templatePath, "_templ.go"), templSrc, 0o644); err != nil {
		return err
	}

	livePath := outputName(templatePath, "_live.go")
	liveSrc, err := newLiveGenerator(templatePath, livePath).run(tf)
	if err != nil {
		return err
	}
	if len(liveSrc) == 0 {
		return nil
	}
	return os.WriteFile(livePath, liveSrc, 0o644)
}

// outputName is the name of a generated file in the template's directory.
func outputName(templatePath, suffix string) string {
	return strings.TrimSuffix(templatePath, filepath.Ext(templatePath)) + suffix
}

// runTemplGenerator returns the Go source templ generates for the file,
// formatted.
func runTemplGenerator(tf *parser.TemplateFile, path string) ([]byte, error) {
	var b bytes.Buffer
	opts := []templgen.GenerateOpt{
		templgen.WithVersion(templ.Version()),
		templgen.WithFileName(path),
	}
	if _, err := templgen.Generate(tf, &b, opts...); err != nil {
		return nil, fmt.Errorf("templ generator: %w", err)
	}
	src, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format templ source: %w", err)
	}
	return src, nil
}
