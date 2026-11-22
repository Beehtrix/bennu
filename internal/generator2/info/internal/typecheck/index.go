// Package typecheck runs the Go type checker over the Go code of templ
// files and answers questions about their nodes.
package typecheck

import (
	"cmp"
	"errors"
	"fmt"
	"go/ast"
	"go/printer"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"golang.org/x/tools/go/packages"
)

// Index allows looking up information about type-checked templ files.
type Index struct {
	decls       map[*parser.HTMLTemplate]FunctionDecl
	expressions map[*parser.Expression]Expression
	err         error
}

func newIndex() *Index {
	return &Index{
		decls:       map[*parser.HTMLTemplate]FunctionDecl{},
		expressions: map[*parser.Expression]Expression{},
	}
}

// LookupFunctionDecl returns a template's checked declaration. It reports
// false for a template that is unknown or failed to compile.
func (x *Index) LookupFunctionDecl(t *parser.HTMLTemplate) (FunctionDecl, bool) {
	sig, ok := x.decls[t]
	return sig, ok
}

// Err returns the compile errors of the templ files as one error, in the
// compiler's order and with the compiler's text, or nil.
func (x *Index) Err() error {
	return x.err
}

// Source is one templ file with its tree.
type Source struct {
	Path string
	Tree *parser.TemplateFile
	// TemplGoPath is the Go file that templ generates for the templ file.
	// During the check, the type check file stands in for it.
	TemplGoPath string
	// ComponentPath is the templ file's component file. During the check,
	// an empty file stands in for it.
	ComponentPath string
}

// FunctionDecl is a declared function as written and as checked.
type FunctionDecl struct {
	Name string
	// IsTempl is true for a function declared with templ, not with func.
	IsTempl bool
	// Receiver is nil for a function without a receiver.
	Receiver *Param
	Params   []Param
	// Generic reports type parameters of the function or of its
	// receiver's type.
	Generic bool
	// Imports are the imports that the declaration names, sorted by path,
	// then name.
	Imports []Import
}

// Param is one parameter or receiver. Text is its type as written, and
// Name is empty for an unnamed one.
type Param struct {
	Name string
	Text string
	Type types.Type
}

// Import is one import of a templ file as its code names it. Name is
// empty for the package's own name, an alias, or "." for a dot import.
type Import struct {
	Name string
	Path string
}

// BuildIndex type checks the Go code of the templ files. The files must stand
// in a Go module. Its error is a failed load; the compile errors are in
// Index.Err. Without a compile error, every template has a signature, and
// every text expression of a template that the check can pass has a type.
func BuildIndex(sources []Source) (*Index, error) {
	x := newIndex()
	if len(sources) == 0 {
		return x, nil
	}
	overlay := map[string][]byte{}
	var dirs []string
	for _, s := range sources {
		abs, err := absolute(s.Path, s.TemplGoPath, s.ComponentPath)
		if err != nil {
			return nil, err
		}
		overlay[abs[1]] = typeCheckFileSource(s)
		overlay[abs[2]] = []byte(s.Tree.Package.Expression.Value + "\n")
		if dir := filepath.Dir(abs[0]); !slices.Contains(dirs, dir) {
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
	slices.SortFunc(pkgs, func(a, b *packages.Package) int { return strings.Compare(a.ID, b.ID) })
	templates := collectTemplates(sources)
	var errs []error
	for _, pkg := range pkgs {
		for _, e := range pkg.Errors {
			if e.Kind == packages.ListError {
				return nil, fmt.Errorf("load the package %s: %s", pkg.PkgPath, e.Msg)
			}
		}
		x.addFunctionDecls(pkg, templates)
		errs = append(errs, compileErrors(pkg, sources)...)
	}
	if x.err = errors.Join(errs...); x.err != nil {
		return x, nil
	}
	for at, t := range templates {
		if _, ok := x.decls[t]; !ok {
			return nil, fmt.Errorf("%s:%d: internal error: the type check gives no signature for the template %s", at.path, at.line, t.Expression.Value)
		}
		for _, e := range textExpressions(t) {
			if _, ok := x.expressions[e]; !ok {
				return nil, fmt.Errorf("%s:%d: internal error: the type check gives no type for the expression %s", at.path, e.Range.From.Line+1, e.Value)
			}
		}
	}
	return x, nil
}

// absolute returns the absolute form of each path.
func absolute(paths ...string) ([]string, error) {
	abs := make([]string, len(paths))
	for i, path := range paths {
		a, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		abs[i] = a
	}
	return abs, nil
}

// location is a position in a templ file, with the line and the column
// counted from 1.
type location struct {
	path      string
	line, col int
}

// locationOf returns the position of the start of a expression within the template source.
func locationOf(path string, e parser.Expression) location {
	return location{path: path, line: int(e.Range.From.Line) + 1, col: int(e.Range.From.Col) + 1}
}

// lineDirective formats a Go line directive, example:
//
//	/*line page.templ:5:7*/
func (l location) lineDirective() string {
	return fmt.Sprintf("/*line %s:%d:%d*/", l.path, l.line, l.col)
}

// typeCheckFileSource returns the text of a templ file's type check file.
func typeCheckFileSource(s Source) []byte {
	w := &checkFileEmitter{}
	w.emitCheckFile(s)
	return w.out.Bytes()
}

// collectTemplates returns each template of the sources keyed by the location
// of its signature.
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

// addFunctionDecls records templates.
func (x *Index) addFunctionDecls(pkg *packages.Package, templates map[location]*parser.HTMLTemplate) {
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
				x.decls[t] = newFunctionDecl(pkg, fn, obj.Signature())
			}
			x.addExpressions(pkg, fn, t)
		}
	}
}

// newFunctionDecl describes a template's checked function: each piece's
// text from its syntax, each type from the checker.
func newFunctionDecl(pkg *packages.Package, fn *ast.FuncDecl, checked *types.Signature) FunctionDecl {
	sig := FunctionDecl{
		Name:    fn.Name.Name,
		IsTempl: true,
		Generic: checked.TypeParams().Len() > 0 || checked.RecvTypeParams().Len() > 0,
		Imports: signatureImports(pkg, fn),
	}
	if fn.Recv != nil && checked.Recv() != nil {
		receivers := paramsOf(pkg.Fset, fn.Recv, func(int) types.Type { return checked.Recv().Type() })
		sig.Receiver = &receivers[0]
	}
	sig.Params = paramsOf(pkg.Fset, fn.Type.Params, func(i int) types.Type { return checked.Params().At(i).Type() })
	return sig
}

// paramsOf returns one Param per name of each field, or one per field
// without a name. checkedType gives the type of the parameter at an index.
//
//	a, b string, c ...int    a string; b string; c ...int
func paramsOf(fset *token.FileSet, fields *ast.FieldList, checkedType func(i int) types.Type) []Param {
	var params []Param
	add := func(name string, field *ast.Field) {
		params = append(params, Param{Name: name, Text: sourceText(fset, field.Type), Type: checkedType(len(params))})
	}
	for _, field := range fields.List {
		if len(field.Names) == 0 {
			add("", field)
		}
		for _, name := range field.Names {
			add(name.Name, field)
		}
	}
	return params
}

// sourceText prints a type expression as Go source.
func sourceText(fset *token.FileSet, e ast.Expr) string {
	var b strings.Builder
	if err := printer.Fprint(&b, fset, e); err != nil {
		// The expression comes from a parsed file, so the printer has no
		// reason to fail; types.ExprString is its shortened form.
		return types.ExprString(e)
	}
	return b.String()
}

// signatureImports returns the imports named by a function's receiver,
// type parameters, parameters and results, sorted by path, then name.
//
//	func page(lv bennu.Ctx, at Time)
//	             ^^^^^         ^^^^
//	             the import of bennu, and the dot import of time
func signatureImports(pkg *packages.Package, fn *ast.FuncDecl) []Import {
	nodes := []ast.Node{fn.Type}
	if fn.Recv != nil {
		nodes = append(nodes, fn.Recv)
	}
	return importsOf(pkg, nodes...)
}

// importsOf returns the imports that the nodes name, sorted by path, then
// name. A name of another package without a package before it comes from a
// dot import.
func importsOf(pkg *packages.Package, nodes ...ast.Node) []Import {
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
	for _, n := range nodes {
		ast.Inspect(n, visit)
	}
	imports := slices.Collect(maps.Keys(seen))
	slices.SortFunc(imports, func(a, b Import) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Name, b.Name))
	})
	return imports
}

// compileErrors returns the package's syntax errors, then its type errors,
// each with the compiler's text and in the compiler's order. An error and
// the lines that continue it, which the compiler starts with a tab, stay
// together: the group counts when any of its lines stands in a templ file.
// An unused import does not count: the type check file holds less code
// than the templ file, and go build reports a truly unused one.
//
//	page.templ:3:7: page redeclared in this block
//	page.go:3:6: 	other declaration of page
func compileErrors(pkg *packages.Package, sources []Source) []error {
	inSource := func(path string) bool {
		return slices.ContainsFunc(sources, func(s Source) bool { return s.Path == path })
	}
	var errs []error
	for _, e := range pkg.Errors {
		if e.Kind == packages.ParseError && slices.ContainsFunc(sources, func(s Source) bool { return strings.HasPrefix(e.Pos, s.Path+":") }) {
			errs = append(errs, fmt.Errorf("%s: %s", e.Pos, e.Msg))
		}
	}
	for i := 0; i < len(pkg.TypeErrors); {
		end := i + 1
		for end < len(pkg.TypeErrors) && strings.HasPrefix(pkg.TypeErrors[end].Msg, "\t") {
			end++
		}
		group := pkg.TypeErrors[i:end]
		i = end
		if strings.Contains(group[0].Msg, "imported and not used") {
			continue
		}
		if !slices.ContainsFunc(group, func(e types.Error) bool { return inSource(e.Fset.Position(e.Pos).Filename) }) {
			continue
		}
		for _, e := range group {
			errs = append(errs, e)
		}
	}
	return errs
}
