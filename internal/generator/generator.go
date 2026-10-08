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
	"slices"
	"strings"
	"unicode"

	"github.com/a-h/templ"
	templgen "github.com/a-h/templ/generator"
	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

// generateFile writes the Go files beside one template file of the package, and names it in an error.
func generateFile(f templsrc.File, lp livePackage, names *gosrc.Names) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("%s: %w", f.Path, err)
		}
	}()
	templSrc, err := runTemplGenerator(f.Tree, f.Path)
	if err != nil {
		return err
	}
	if err := os.WriteFile(outputName(f.Path, "_templ.go"), templSrc, 0o644); err != nil {
		return err
	}

	livePath := outputName(f.Path, "_live.go")
	liveSrc, err := newLiveGenerator(f.Path, livePath, lp, names).run(f)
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

// Generate generates for a .templ file, or for every one under a directory.
func Generate(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	names := gosrc.NewNames()
	if !info.IsDir() {
		path = filepath.Clean(path)
		lp, err := loadLivePackage(filepath.Dir(path), names)
		if err != nil {
			return err
		}
		f, ok := lp.templates.File(path)
		if !ok {
			return fmt.Errorf("%s: not a .templ file", path)
		}
		return generateFile(f, lp, names)
	}
	dirs, err := templDirs(path)
	if err != nil {
		return err
	}
	for _, dir := range dirs {
		lp, err := loadLivePackage(dir, names)
		if err != nil {
			return err
		}
		for _, f := range lp.templates.Files() {
			if err := generateFile(f, lp, names); err != nil {
				return err
			}
		}
	}
	return nil
}

// templDirs lists the directories under root that hold .templ files, except the skipped ones.
func templDirs(root string) ([]string, error) {
	var dirs []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && p != root && skipped(d.Name()) {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".templ") && !slices.Contains(dirs, filepath.Dir(p)) {
			dirs = append(dirs, filepath.Dir(p))
		}
		return nil
	})
	return dirs, err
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
