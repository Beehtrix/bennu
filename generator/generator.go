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
	"github.com/bilus/live-templ/gosrc"
	"github.com/bilus/live-templ/transform"
)

// Generate writes the generated Go files in the same directory as the template.
func Generate(templatePath string) error {
	pkg, err := gosrc.Parse(filepath.Dir(templatePath))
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
	liveSrc, err := newLiveGenerator(templatePath, livePath, pkg).run(tf)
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
	return tf, nil
}

// outputName is the name of a generated file in the template's directory.
func outputName(templatePath, suffix string) string {
	return strings.TrimSuffix(templatePath, filepath.Ext(templatePath)) + suffix
}

// GeneratePath generates for a .templ file, or for every one under a directory.
func GeneratePath(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return generateFile(path)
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
		return generateFile(p)
	})
}

// generateFile generates for one template and names it in an error.
func generateFile(path string) error {
	if err := Generate(path); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// skipped reports whether the walk leaves the directory out.
func skipped(name string) bool {
	return name == "testdata" || name == "vendor" || name == "node_modules" ||
		strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
}

// runTemplGenerator returns templ's Go source for the file, with livegen's guard.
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
	fmt.Fprintf(&b, "\n// %s guards the file livegen wrote. A stock templ generate drops the\n// guard, and %s stops compiling, so run livegen instead.\nvar %s struct{}\n", guard, live, guard)
	src, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format templ source: %w", err)
	}
	return src, nil
}

// guardName returns livegen's guard for a template's files: livegen_board for board.templ.
func guardName(templatePath string) string {
	base := strings.TrimSuffix(filepath.Base(templatePath), filepath.Ext(templatePath))
	return "livegen_" + strings.Map(func(r rune) rune {
		if r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return '_'
	}, base)
}
