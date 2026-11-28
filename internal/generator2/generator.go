// Package generator2 generates the Go files of templ files: it loads the
// files, chooses the ones to generate, and writes what package emit returns.
package generator2

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/bilus/bennu/internal/generator2/emit"
	"github.com/bilus/bennu/internal/generator2/info"
	"github.com/bilus/bennu/internal/generator2/rewrite"
)

// Generate generates the Go files of every templ file under dir. It writes no
// file when it returns an error. The path is absolute or relative to the
// working directory.
func Generate(dir string) error {
	m, err := load(dir)
	if err != nil {
		return err
	}
	return write(allFiles(m))
}

// GenerateFiles generates the Go files of the named templ files alone. It still
// reads and type checks every templ file under dir, and it writes no file when
// it returns an error. All paths are absolute or relative to the working
// directory.
//
// TODO(bilus): It exists to facilitate testing during development of the new
// generator.
func GenerateFiles(dir string, paths ...string) error {
	m, err := load(dir)
	if err != nil {
		return err
	}
	chosen, err := chooseFiles(dir, allFiles(m), paths)
	if err != nil {
		return err
	}
	return write(chosen)
}

// load reads and type checks the module under dir. This package alone
// resolves a relative path against the working directory; the packages
// below it take absolute paths.
func load(dir string) (*info.Module, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve %s: %w", dir, err)
	}
	return info.Load(root)
}

// source is a templ file with its package.
type source struct {
	pkg  *info.Package
	file info.TemplFile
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
			return nil, fmt.Errorf("resolve %s: %w", path, err)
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
	var outs []emit.Output
	for _, s := range sources {
		rewrite.Handlers(s.pkg, s.file)
		if err := rewrite.TemplateCalls(s.pkg, s.file); err != nil {
			return err
		}
		rewrite.Values(s.pkg, s.file)
		generated, err := emit.Emit(s.pkg, s.file)
		if err != nil {
			return err
		}
		outs = append(outs, generated...)
	}
	for _, o := range outs {
		//nolint:gosec // A generated source file has the mode of a source file.
		if err := os.WriteFile(o.Path(), o.Text(), 0o644); err != nil {
			return fmt.Errorf("write %s: %w", o.Path(), err)
		}
	}
	return nil
}
