// Package emit writes the contents of the Go files that belong to a .templ
// file.
package emit

import (
	"bytes"
	"cmp"
	"fmt"
	"go/format"
	"maps"
	"slices"

	"github.com/a-h/templ"
	templgen "github.com/a-h/templ/generator"
	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info"
	"github.com/bilus/bennu/internal/generator2/internal/generr"
	"github.com/bilus/bennu/internal/gosrc"
)

// Output is one generated file.
type Output struct {
	path string
	text []byte
}

// livegenImport is the import of the runtime's package for generated code.
var livegenImport = info.NewImportStatement("", "github.com/bilus/bennu/livegen")

// templImport is the import of templ's runtime for generated code.
var templImport = info.NewImportStatement("", "github.com/a-h/templ")

// Emit returns the Go files generated based on a .templ file.
func Emit(p *info.Package, f info.TemplFile) ([]Output, error) {
	templGo, err := templCode(f)
	if err != nil {
		return nil, generr.WrapTemplateError(f.Path(), err)
	}
	outs := []Output{{path: f.TemplGoPath(), text: templGo}}
	component, err := componentCode(p, f)
	if err != nil {
		return nil, generr.WrapTemplateError(f.Path(), err)
	}
	if component != nil {
		outs = append(outs, Output{path: f.ComponentPath(), text: component})
	}
	return outs, nil
}

// Path returns where the file belongs.
func (o Output) Path() string {
	return o.path
}

// Text returns the file's content.
func (o Output) Text() []byte {
	return bytes.Clone(o.text)
}

// templCode returns the Go source that templ generates for a templ file.
func templCode(f info.TemplFile) ([]byte, error) {
	var b bytes.Buffer
	if _, err := templgen.Generate(f.Tree(), &b, templgen.WithVersion(templ.Version()), templgen.WithFileName(f.Path())); err != nil {
		return nil, fmt.Errorf("templ generator: %w", err)
	}
	src, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format templ's Go file: %w", err)
	}
	return gosrc.PlaceDirectives(src, f.TemplGoPath()), nil
}

// componentCode returns the Go source with a tree function for each live
// template of a templ file, or nil for a file without one.
func componentCode(p *info.Package, f info.TemplFile) ([]byte, error) {
	w := newCodeEmitter(f.Path())
	live := false
	var handlers []info.HandlerAttribute
	for _, n := range f.Tree().Nodes {
		node, ok := n.(*parser.HTMLTemplate)
		if !ok {
			continue
		}
		t, ok := p.LookupTemplate(node)
		if !ok || !t.IsLive() {
			continue
		}
		statics, err := collectStatics(p, node.Children)
		if err != nil {
			return nil, err
		}
		slots, err := collectSlots(p, node.Children)
		if err != nil {
			return nil, err
		}
		if len(statics) != len(slots)+1 {
			return nil, fmt.Errorf("internal error: the template %s has %d static parts for %d slots", t.Decl().Name(), len(statics), len(slots))
		}
		if err := w.emitTreeFunc(t, statics, slots); err != nil {
			return nil, err
		}
		handlers = append(handlers, p.LookupHandlers(node)...)
		live = true
	}
	if !live {
		return nil, nil
	}
	for _, table := range dispatchTables(handlers) {
		w.emitDispatchTable(table)
	}
	formatted, err := format.Source(w.source(f.Tree().Package.Expression.Value))
	if err != nil {
		return nil, fmt.Errorf("internal error: format the live file of %s: %w", f.Path(), err)
	}
	return gosrc.PlaceDirectives(formatted, f.ComponentPath()), nil
}

// useImport records imports that the emitted code names.
func (w *codeEmitter) useImport(imports ...info.ImportStatement) {
	if w.imports == nil {
		w.imports = map[info.ImportStatement]bool{}
	}
	for _, i := range imports {
		w.imports[i] = true
	}
}

// useReferencedImports records the import that the file needs for each reference
// of code copied from the templ file.
func (w *codeEmitter) useReferencedImports(refs []info.ImportReference) {
	for _, r := range refs {
		w.useImport(r.Statement())
	}
}

func (w *codeEmitter) source(packageClause string) []byte {
	imports := slices.Collect(maps.Keys(w.imports))
	slices.SortFunc(imports, func(a, b info.ImportStatement) int {
		return cmp.Or(cmp.Compare(a.Path(), b.Path()), cmp.Compare(a.Name(), b.Name()))
	})
	head := qudyCapture(func() { w.emitHeader(packageClause, imports) })
	return append([]byte(head), w.out.Bytes()...)
}

// newCodeEmitter creates an emitter with no output, for the templ file at
// templPath.
func newCodeEmitter(templPath string) *codeEmitter {
	var w codeEmitter
	w.templPath = templPath
	return &w
}
