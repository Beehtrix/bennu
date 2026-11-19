// Package generator2 generates the component files (i.e. generated Go code) of
// templ files.
package generator2

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/a-h/templ"
	templgen "github.com/a-h/templ/generator"

	"github.com/bilus/bennu/internal/generator2/info"
)

// Generate generates the Go files of every templ file under dir. It
// writes no file when it returns an error.
func Generate(dir string) error {
	m, err := info.Load(dir)
	if err != nil {
		return err
	}
	return write(allFiles(m))
}

// GenerateFiles generates the Go files of the named templ files alone. It
// still reads and type checks every templ file under dir, and it writes no
// file when it returns an error.
//
// TODO(bilus): It exists to facilitate testing during development of the new generator.
func GenerateFiles(dir string, paths ...string) error {
	m, err := info.Load(dir)
	if err != nil {
		return err
	}
	chosen, err := chooseFiles(dir, allFiles(m), paths)
	if err != nil {
		return err
	}
	return write(chosen)
}

// source is a templ file with its package.
type source struct {
	pkg  *info.Package
	file info.File
}

// output is a file to write.
type output struct {
	path string
	text []byte
}

// allFiles returns every templ file of the module with its package.
func allFiles(m *info.Module) []source {
	var all []source
	for _, p := range m.Packages() {
		for _, f := range p.Files() {
			all = append(all, source{pkg: p, file: f})
		}
	}
	return all
}

// chooseFiles returns the sources at the paths, or an error for a path
// without a templ file among the sources.
func chooseFiles(dir string, all []source, paths []string) ([]source, error) {
	var chosen []source
	for _, path := range paths {
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		i := slices.IndexFunc(all, func(s source) bool { return s.file.Path() == abs })
		if i < 0 {
			return nil, fmt.Errorf("%s: no templ file of this name under %s", path, dir)
		}
		chosen = append(chosen, all[i])
	}
	return chosen, nil
}

// write generates the Go files of the sources, and writes them once all
// of them exist.
func write(sources []source) error {
	var outs []output
	for _, s := range sources {
		generated, err := generateFile(s.pkg, s.file)
		if err != nil {
			return err
		}
		outs = append(outs, generated...)
	}
	for _, o := range outs {
		if err := os.WriteFile(o.path, o.text, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// generateFile returns the component file of one templ file, and its live
// file when the templ file holds a live template.
func generateFile(p *info.Package, f info.File) ([]output, error) {
	path := f.Path()
	base := strings.TrimSuffix(path, ".templ")
	var b bytes.Buffer
	if _, err := templgen.Generate(f.Tree(), &b, templgen.WithVersion(templ.Version()), templgen.WithFileName(path)); err != nil {
		return nil, fmt.Errorf("%s: templ generator: %w", path, err)
	}
	component, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("%s: format the component file: %w", path, err)
	}
	outs := []output{{path: base + "_templ.go", text: component}}
	live, err := liveFile(p, f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if live != nil {
		outs = append(outs, output{path: base + "_live.go", text: live})
	}
	return outs, nil
}
