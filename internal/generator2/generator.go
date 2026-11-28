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
	"github.com/bilus/bennu/internal/generator2/internal/generr"
	"github.com/bilus/bennu/internal/generator2/rewrite"
)

// Option changes how Generate and GenerateFiles run.
type Option func(*options)

// WithCWD makes dir, an absolute path, the working directory of a call.
func WithCWD(dir string) Option {
	return func(o *options) { o.cwd = dir }
}

// Generate generates the Go files of every templ file under dir. It writes no
// file when it returns an error. The path is absolute or relative to the
// working directory, and an error names a templ file relative to it.
func Generate(dir string, opts ...Option) error {
	cwd, err := workingDir(opts)
	if err != nil {
		return err
	}
	return generr.RelativePaths(cwd, generateAll(absolute(cwd, dir)))
}

// GenerateFiles generates the Go files of the named templ files alone. It still
// reads and type checks every templ file under dir, and it writes no file when
// it returns an error. All paths are absolute or relative to the working
// directory, and an error names a templ file relative to it.
//
// TODO(bilus): It exists to facilitate testing during development of the new
// generator.
func GenerateFiles(dir string, paths []string, opts ...Option) error {
	cwd, err := workingDir(opts)
	if err != nil {
		return err
	}
	return generr.RelativePaths(cwd, generateChosen(cwd, absolute(cwd, dir), dir, paths))
}

// options holds what the options of a call set.
type options struct {
	cwd string // empty for the process's working directory
}

// workingDir returns the directory of a call's relative paths: the one of
// WithCWD, or the process's working directory at the call. The process's
// is read here alone, at the boundary of the library.
func workingDir(opts []Option) (string, error) {
	var o options
	for _, opt := range opts {
		opt(&o)
	}
	if o.cwd == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("read the working directory: %w", err)
		}
		return cwd, nil
	}
	if !filepath.IsAbs(o.cwd) {
		return "", fmt.Errorf("the working directory %s is not absolute", o.cwd)
	}
	return o.cwd, nil
}

// absolute returns path, joined to cwd when it is relative.
func absolute(cwd, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(cwd, path)
}

// generateAll writes the Go files of every templ file under root.
func generateAll(root string) error {
	m, err := info.Load(root)
	if err != nil {
		return err
	}
	return write(allFiles(m))
}

// generateChosen writes the Go files of the templ files at the paths, which
// stand under root. A relative path is relative to cwd.
func generateChosen(cwd, root, dir string, paths []string) error {
	m, err := info.Load(root)
	if err != nil {
		return err
	}
	chosen, err := chooseFiles(cwd, dir, allFiles(m), paths)
	if err != nil {
		return err
	}
	return write(chosen)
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
// without a templ file among the sources. A relative path is relative to
// cwd.
func chooseFiles(cwd, dir string, all []source, paths []string) ([]source, error) {
	var chosen []source
	for _, path := range paths {
		abs := absolute(cwd, path)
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
