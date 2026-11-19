// Package typecheck runs the Go type checker over the Go code of templ
// files and answers questions about their nodes.
package typecheck

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/types"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"golang.org/x/tools/go/packages"
)

// Index answers questions about checked templ files.
type Index struct {
	signatures map[*parser.HTMLTemplate]*types.Signature
	imports    map[*parser.HTMLTemplate][]Import
	errors     []Error
}

func newIndex() *Index {
	return &Index{
		signatures: map[*parser.HTMLTemplate]*types.Signature{},
		imports:    map[*parser.HTMLTemplate][]Import{},
	}
}

// Signature returns a template's checked signature. It reports false for
// a template of another index or one that failed to compile.
func (x *Index) Signature(t *parser.HTMLTemplate) (*types.Signature, bool) {
	sig, ok := x.signatures[t]
	return sig, ok
}

// Imports returns the imports that a template's signature names, sorted
// by path, then name.
func (x *Index) Imports(t *parser.HTMLTemplate) []Import {
	return slices.Clone(x.imports[t])
}

// Errors returns the compile errors inside the templ files, sorted by
// path and line.
func (x *Index) Errors() []Error {
	return slices.Clone(x.errors)
}

// Source is one templ file with its tree.
type Source struct {
	Path string
	Tree *parser.TemplateFile
}

// Import is one import of a templ file as its code names it. Name is
// empty for the package's own name, an alias, or "." for a dot import.
type Import struct {
	Name string
	Path string
}

// Error is a compile error at a line of a templ file.
type Error struct {
	Path string
	Line int
	Msg  string
}

// BuildIndex type checks the Go code of the templ files. The files must stand
// in a Go module. Its error is a failed load; the compile errors are in
// Index.Errors. Without a compile error, every template has a signature.
func BuildIndex(sources []Source) (*Index, error) {
	x := newIndex()
	if len(sources) == 0 {
		return x, nil
	}
	overlay := map[string][]byte{}
	var dirs []string
	for _, s := range sources {
		abs, err := filepath.Abs(s.Path)
		if err != nil {
			return nil, err
		}
		base := strings.TrimSuffix(abs, ".templ")
		overlay[base+"_templ.go"] = checkFile(s)
		overlay[base+"_live.go"] = []byte(s.Tree.Package.Expression.Value + "\n")
		if dir := filepath.Dir(abs); !slices.Contains(dirs, dir) {
			dirs = append(dirs, dir)
		}
	}
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles | packages.NeedImports |
			packages.NeedDeps | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedTypesSizes,
		Dir:     dirs[0],
		Overlay: overlay,
	}
	pkgs, err := packages.Load(cfg, dirs...)
	if err != nil {
		return nil, fmt.Errorf("load the packages: %w", err)
	}
	templates := collectTemplates(sources)
	for _, pkg := range pkgs {
		for _, e := range pkg.Errors {
			if e.Kind == packages.ListError {
				return nil, fmt.Errorf("load the package %s: %s", pkg.PkgPath, e.Msg)
			}
		}
		x.addSignatures(pkg, templates)
		x.addErrors(pkg, sources)
	}
	slices.SortStableFunc(x.errors, func(a, b Error) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line))
	})
	if len(x.errors) > 0 {
		return x, nil
	}
	for at, t := range templates {
		if _, ok := x.signatures[t]; !ok {
			return nil, fmt.Errorf("%s:%d: internal error: the type check gives no signature for the template %s", at.path, at.line, t.Expression.Value)
		}
	}
	return x, nil
}

// location is a position in a templ file, with the line and the column
// counted from 1.
type location struct {
	path      string
	line, col int
}

// locationOf returns the place where a templ expression starts.
func locationOf(path string, e parser.Expression) location {
	return location{path: path, line: int(e.Range.From.Line) + 1, col: int(e.Range.From.Col) + 1}
}

// lineDirective returns the Go comment that gives the next token this
// location.
//
//	/*line page.templ:5:7*/
func (l location) lineDirective() string {
	return fmt.Sprintf("/*line %s:%d:%d*/", l.path, l.line, l.col)
}

// checkFile returns the text of a templ file's type check file.
func checkFile(s Source) []byte {
	w := &checkFileEmitter{}
	w.emitCheckFile(s)
	return w.out.Bytes()
}

// collectTemplates returns each template of the sources by the location of
// its signature.
func collectTemplates(sources []Source) map[location]*parser.HTMLTemplate {
	templates := map[location]*parser.HTMLTemplate{}
	for _, s := range sources {
		for _, n := range s.Tree.Nodes {
			if t, ok := n.(*parser.HTMLTemplate); ok {
				templates[locationOf(s.Path, t.Expression)] = t
			}
		}
	}
	return templates
}

// addSignatures records the signature, with the imports it names, of each
// function of the package that starts at a template's location. A template with a receiver starts at the
// receiver, any other at its name.
func (x *Index) addSignatures(pkg *packages.Package, templates map[location]*parser.HTMLTemplate) {
	for _, file := range pkg.Syntax {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			start := fn.Name.Pos()
			if fn.Recv != nil {
				start = fn.Recv.Opening
			}
			pos := pkg.Fset.Position(start)
			t, ok := templates[location{path: pos.Filename, line: pos.Line, col: pos.Column}]
			if !ok {
				continue
			}
			if obj, ok := pkg.TypesInfo.Defs[fn.Name].(*types.Func); ok {
				x.signatures[t] = obj.Signature()
				x.imports[t] = signatureImports(pkg, fn)
			}
		}
	}
}

// signatureImports returns the imports named by a function's receiver,
// type parameters, parameters and results, sorted by path, then name.
//
//	func page(lv bennu.Ctx, at Time)
//	             ^^^^^         ^^^^
//	             the import of bennu, and the dot import of time
func signatureImports(pkg *packages.Package, fn *ast.FuncDecl) []Import {
	seen := map[Import]bool{}
	var visit func(ast.Node) bool
	visit = func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			// The selected name belongs to the package before the dot.
			ast.Inspect(n.X, visit)
			return false
		case *ast.Ident:
			switch obj := pkg.TypesInfo.Uses[n].(type) {
			case nil:
			case *types.PkgName:
				name := obj.Name()
				if name == obj.Imported().Name() {
					name = ""
				}
				seen[Import{Name: name, Path: obj.Imported().Path()}] = true
			default:
				if from := obj.Pkg(); from != nil && from != pkg.Types {
					seen[Import{Name: ".", Path: from.Path()}] = true
				}
			}
		}
		return true
	}
	if fn.Recv != nil {
		ast.Inspect(fn.Recv, visit)
	}
	ast.Inspect(fn.Type, visit)
	imports := slices.Collect(maps.Keys(seen))
	slices.SortFunc(imports, func(a, b Import) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Name, b.Name))
	})
	return imports
}

// addErrors records the package's syntax and type errors that stand in a
// templ file. It leaves out an unused import: the type check file holds
// less code than the templ file, and go build reports a truly unused one.
func (x *Index) addErrors(pkg *packages.Package, sources []Source) {
	add := func(path string, line int, msg string) {
		inSource := slices.ContainsFunc(sources, func(s Source) bool { return s.Path == path })
		if inSource && !strings.Contains(msg, "imported and not used") {
			x.errors = append(x.errors, Error{Path: path, Line: line, Msg: msg})
		}
	}
	for _, e := range pkg.Errors {
		if e.Kind != packages.ParseError {
			continue
		}
		if path, line, ok := splitPosition(e.Pos); ok {
			add(path, line, e.Msg)
		}
	}
	for _, e := range pkg.TypeErrors {
		pos := e.Fset.Position(e.Pos)
		add(pos.Filename, pos.Line, e.Msg)
	}
}

// splitPosition splits the position of a loader's error into its path and
// its line. It reports false for a position without a line.
//
//	/app/page.templ:3:19    /app/page.templ, 3
//	/app/page.templ:3       /app/page.templ, 3
func splitPosition(pos string) (path string, line int, ok bool) {
	i := strings.LastIndexByte(pos, ':')
	if i < 0 {
		return "", 0, false
	}
	last, err := strconv.Atoi(pos[i+1:])
	if err != nil {
		return "", 0, false
	}
	rest := pos[:i]
	if j := strings.LastIndexByte(rest, ':'); j >= 0 {
		if line, err := strconv.Atoi(rest[j+1:]); err == nil {
			return rest[:j], line, true
		}
	}
	return rest, last, true
}
