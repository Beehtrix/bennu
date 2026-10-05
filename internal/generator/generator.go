// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package generator writes the Go files behind a .templ file.
package generator

import (
	"bytes"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/a-h/templ"
	templgen "github.com/a-h/templ/generator"
	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
	"github.com/bilus/bennu/internal/transform"
)

// generateFile writes the Go files beside one template, and names it in an error.
func generateFile(templatePath string, names *gosrc.Names) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("%s: %w", templatePath, err)
		}
	}()
	pkg, err := gosrc.Parse(filepath.Dir(templatePath), names)
	if err != nil {
		return err
	}
	tf, err := parseTemplate(templatePath, pkg)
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
	liveSrc, err := newLiveGenerator(templatePath, livePath, pkg, names).run(tf)
	if err != nil {
		return err
	}
	if len(liveSrc) == 0 {
		return nil
	}
	return os.WriteFile(livePath, liveSrc, 0o644)
}

// parseTemplate parses a template file and applies every transform to it.
func parseTemplate(path string, pkg gosrc.Package) (*parser.TemplateFile, error) {
	tf, err := parser.Parse(path)
	if err != nil {
		return nil, err
	}
	if err := transform.ApplyAll(tf, pkg); err != nil {
		return nil, err
	}
	if err := importLivegen(tf); err != nil {
		return nil, err
	}
	return tf, nil
}

// importLivegen imports the livegen package into a transformed file that names it.
func importLivegen(tf *parser.TemplateFile) error {
	var b bytes.Buffer
	if err := tf.Write(&b); err != nil {
		return fmt.Errorf("write the transformed template: %w", err)
	}
	if !livegenName.MatchString(b.String()) {
		return nil
	}
	for _, n := range tf.Nodes {
		g, ok := n.(*parser.TemplateFileGoExpression)
		if !ok {
			continue
		}
		imports, err := gosrc.ParseImports("package p\n" + g.Expression.Value)
		if err != nil {
			return err
		}
		for _, imp := range imports {
			if imp.Path == templsrc.LivegenPkgPath {
				return nil
			}
		}
	}
	imp := &parser.TemplateFileGoExpression{Expression: parser.Expression{Value: fmt.Sprintf("import %q", templsrc.LivegenPkgPath)}}
	tf.Nodes = append([]parser.TemplateFileNode{imp}, tf.Nodes...)
	return nil
}

// outputName is the name of a generated file in the template's directory.
func outputName(templatePath, suffix string) string {
	return strings.TrimSuffix(templatePath, filepath.Ext(templatePath)) + suffix
}

// Generate generates for a .templ file, or for every one under a directory.
func Generate(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	names := gosrc.NewNames()
	if !info.IsDir() {
		return generateFile(path, names)
	}
	return filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && p != path && skipped(d.Name()) {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".templ") {
			return nil
		}
		return generateFile(p, names)
	})
}

// skipped reports whether the walk leaves the directory out.
func skipped(name string) bool {
	return name == "testdata" || name == "vendor" || name == "node_modules" ||
		strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
}

// runTemplGenerator returns templ's Go source for the file, with the bennu CLI's guard.
func runTemplGenerator(tf *parser.TemplateFile, path string) ([]byte, error) {
	var b bytes.Buffer
	opts := []templgen.GenerateOpt{
		templgen.WithVersion(templ.Version()),
		templgen.WithFileName(path),
	}
	if _, err := templgen.Generate(tf, &b, opts...); err != nil {
		return nil, fmt.Errorf("templ generator: %w", err)
	}
	guard, live := guardName(path), filepath.Base(outputName(path, "_live.go"))
	fmt.Fprintf(&b, "\n// %s guards the file bennu wrote. A stock templ generate drops the\n// guard, and %s stops compiling, so run bennu instead.\nvar %s struct{}\n", guard, live, guard)
	src, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format templ source: %w", err)
	}
	return src, nil
}

// guardName returns the bennu CLI's guard for a template's files: bennu_board for board.templ.
func guardName(templatePath string) string {
	base := strings.TrimSuffix(filepath.Base(templatePath), filepath.Ext(templatePath))
	return "bennu_" + strings.Map(func(r rune) rune {
		if r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return '_'
	}, base)
}
