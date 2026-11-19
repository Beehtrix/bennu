// Package generator2 generates the component files (i.e. generated Go code) of
// templ files.
package generator2

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"strings"

	"github.com/a-h/templ"
	templgen "github.com/a-h/templ/generator"

	"github.com/bilus/bennu/internal/generator2/info"
)

// Generate generates the component files of every .templ file under dir.
func Generate(dir string) error {
	m, err := info.Load(dir)
	if err != nil {
		return err
	}
	for _, p := range m.Packages() {
		for _, f := range p.Files() {
			if err := generateFile(p, f); err != nil {
				return err
			}
		}
	}
	return nil
}

// generateFile writes the component file of one templ file.
func generateFile(p *info.Package, f info.File) error {
	path := f.Path()
	var b bytes.Buffer
	if _, err := templgen.Generate(f.Tree(), &b, templgen.WithVersion(templ.Version()), templgen.WithFileName(path)); err != nil {
		return fmt.Errorf("%s: templ generator: %w", path, err)
	}
	src, err := format.Source(b.Bytes())
	if err != nil {
		return fmt.Errorf("%s: format the component file: %w", path, err)
	}
	if err := os.WriteFile(strings.TrimSuffix(path, ".templ")+"_templ.go", src, 0o644); err != nil {
		return err
	}
	live, err := liveFile(p, f)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if live == nil {
		return nil
	}
	return os.WriteFile(strings.TrimSuffix(path, ".templ")+"_live.go", live, 0o644)
}
