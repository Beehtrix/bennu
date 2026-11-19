// Package generator2 generates the component files (i.e. generated Go code) of
// templ files.
package generator2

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

// Generate generates the component files of every .templ file under dir.
func Generate(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".templ") {
			continue
		}
		if err := generateFile(filepath.Join(dir, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

// generateFile writes the component file of one templ file.
func generateFile(path string) error {
	tf, err := parser.Parse(path)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	var b bytes.Buffer
	if _, err := templgen.Generate(tf, &b, templgen.WithVersion(templ.Version()), templgen.WithFileName(path)); err != nil {
		return fmt.Errorf("%s: templ generator: %w", path, err)
	}
	src, err := format.Source(b.Bytes())
	if err != nil {
		return fmt.Errorf("%s: format the component file: %w", path, err)
	}
	if err := os.WriteFile(strings.TrimSuffix(path, ".templ")+"_templ.go", src, 0o644); err != nil {
		return err
	}
	live, err := liveFile(tf)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if live == nil {
		return nil
	}
	return os.WriteFile(strings.TrimSuffix(path, ".templ")+"_live.go", live, 0o644)
}
