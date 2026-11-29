package typecheck

import (
	"cmp"
	"errors"
	"fmt"
	"go/ast"
	goparser "go/parser"
	"go/printer"
	"go/token"
	"go/types"
	"iter"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"golang.org/x/tools/go/packages"

	"github.com/bilus/bennu/internal/generator2/internal/generr"
)

// Declarations holds type-checked declarations of .templ files.
type Declarations struct {
	files     []TemplFile
	pkgs      []*packages.Package
	templates map[location]*parser.HTMLTemplate
	decls     map[*parser.HTMLTemplate]FunctionDecl
}

// TemplSuffix ends the name of a templ file.
const TemplSuffix = ".templ"

// The suffixes of the two Go files generated for a templ file.
const (
	templGoSuffix   = "_templ.go"
	componentSuffix = "_live.go"
)

// TemplFile is one templ file with its AST tree, before the type check.
type TemplFile struct {
	Path string
	Tree *parser.TemplateFile
}

// FunctionDecl is a type-checked function declaration (`templ` or `func`),
// examples:
//
//	func formatTime(t time.Time) string { ...
//	templ page(lv bennu.Ctx, at Time) { ...
type FunctionDecl struct {
	Name string
	// PkgPath is the path of the package that declares the function.
	PkgPath string
	// IsTempl is true for a function declared with `templ`, not with `func`.
	IsTempl bool
	// Receiver is nil for a function without a receiver.
	Receiver *Param
	Params   []Param
	Generic  bool
	// Imports are the imports that the declaration uses.
	Imports []ImportReference
}

// Param is a parameter or receiver.
type Param struct {
	// Name is empty for an anonymous parameter or receiver.
	Name string
	Type Type
}

// Type is a checked Go type with the code that names it.
type Type struct {
	types.Type
	// Fragment contains the original source code.
	Fragment string
	// Results are the parts of a call's results, for a types.Tuple alone.
	Results []Type
}

// ImportStatement is an import that a templ file declares. The type check
// file copies the templ file's imports, so they resolve to the right packages
// in any Go file generated from that templ file.
type ImportStatement struct {
	// Name is empty for the package's own name, an alias, or "." for a dot
	// import.
	Name string
	Path string
}

// ImportReference is an import that checked code uses, by a package's name or
// through a dot import.
type ImportReference struct {
	// Name is empty for the package's own name, an alias, or "." for a dot
	// import.
	Name string
	Path string
}

// ParseDeclarations type checks the declarations of templ files, or returns their compile errors.
func ParseDeclarations(files []TemplFile) (*Declarations, error) {
	if err := checkAbsolute(files); err != nil {
		return nil, err
	}
	d := &Declarations{
		files:     files,
		templates: collectTemplates(files),
		decls:     map[*parser.HTMLTemplate]FunctionDecl{},
		pkgs:      nil,
	}
	if len(files) == 0 {
		return d, nil
	}
	overlay := map[string][]byte{}
	var dirs []string
	for _, s := range files {
		overlay[s.TemplGoPath()] = buildCheckFileSource(s, false /* declarations only */)
		overlay[s.ComponentPath()] = []byte(s.Tree.Package.Expression.Value + "\n")
		if dir := filepath.Dir(s.Path); !slices.Contains(dirs, dir) {
			dirs = append(dirs, dir)
		}
	}
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles | packages.NeedImports | packages.NeedModule |
			packages.NeedDeps | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedTypesSizes,
		Dir:     dirs[0],
		Overlay: overlay,
	}
	pkgs, err := packages.Load(cfg, dirs...)
	if err != nil {
		return nil, fmt.Errorf("load the packages: %w", err)
	}
	slices.SortFunc(pkgs, func(a, b *packages.Package) int { return strings.Compare(a.ID, b.ID) })
	d.pkgs = pkgs
	var errs []error
	for _, pkg := range pkgs {
		for _, e := range pkg.Errors {
			if e.Kind == packages.ListError {
				return nil, fmt.Errorf("load the package %s: %s", pkg.PkgPath, e.Msg)
			}
		}
		for fn, t := range templateFuncs(pkg, d.templates) {
			if obj, ok := pkg.TypesInfo.Defs[fn.Name].(*types.Func); ok {
				d.decls[t] = newFunctionDecl(pkg, fn, obj.Signature(), true)
			}
		}
		errs = append(errs, compileErrors(pkg, files)...)
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	for at, t := range d.templates {
		if _, ok := d.decls[t]; !ok {
			return nil, fmt.Errorf("%s:%d: internal error: the type check gives no signature for the template %s", at.path, at.line, t.Expression.Value)
		}
	}
	return d, nil
}

// Imports returns the imports that the templ file declares, in its order.
func (s TemplFile) Imports() []ImportStatement {
	if s.Tree == nil {
		return nil
	}
	var imports []ImportStatement
	for _, n := range s.Tree.Nodes {
		block, ok := n.(*parser.TemplateFileGoExpression)
		if !ok {
			continue
		}
		// A block that fails to parse is the compiler's to report.
		file, err := goparser.ParseFile(token.NewFileSet(), "", "package p\n"+block.Expression.Value, goparser.ImportsOnly)
		if err != nil {
			continue
		}
		for _, spec := range file.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				continue
			}
			name := ""
			if spec.Name != nil {
				name = spec.Name.Name
			}
			imports = append(imports, ImportStatement{Name: name, Path: path})
		}
	}
	return imports
}

// TemplGoPath returns the path of the Go file that templ generates for the
// templ file: X_templ.go beside X.templ.
func (s TemplFile) TemplGoPath() string {
	return strings.TrimSuffix(s.Path, TemplSuffix) + templGoSuffix
}

// ComponentPath returns the path of the templ file's component file:
// X_live.go beside X.templ.
func (s TemplFile) ComponentPath() string {
	return strings.TrimSuffix(s.Path, TemplSuffix) + componentSuffix
}

// LookupFunctionDecl returns a template's checked declaration. It reports
// false for a template of no source.
func (d *Declarations) LookupFunctionDecl(t *parser.HTMLTemplate) (FunctionDecl, bool) {
	sig, ok := d.decls[t]
	return sig, ok
}

// findFile returns the templ file whose type check file stands at the
// absolute path, and false for any other file.
func (d *Declarations) findFile(absPath string) (TemplFile, bool) {
	for _, s := range d.files {
		// The type check file stands at the path of templ's own Go file.
		if s.TemplGoPath() == absPath {
			return s, true
		}
	}
	var zero TemplFile
	return zero, false
}

// checkAbsolute returns an error for the first templ file with a relative
// path. A relative path would depend on the working directory, which can
// change.
func checkAbsolute(files []TemplFile) error {
	for _, f := range files {
		if !filepath.IsAbs(f.Path) {
			return fmt.Errorf("internal error: the path %s is not absolute", f.Path)
		}
	}
	return nil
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

// String formats the location as path:line:col.
func (l location) String() string {
	return fmt.Sprintf("%s:%d:%d", l.path, l.line, l.col)
}

// buildCheckFileSource returns the text of a templ file's type check file, for
// the definitions or for the declarations.
func buildCheckFileSource(s TemplFile, definitions bool) []byte {
	return []byte(qudyCapture(func() { emitCheckFile(s, definitions) }))
}

// collectTemplates returns each template of the files keyed by the location
// of its signature.
func collectTemplates(files []TemplFile) map[location]*parser.HTMLTemplate {
	templates := map[location]*parser.HTMLTemplate{}
	for _, s := range files {
		for _, n := range s.Tree.Nodes {
			if t, ok := n.(*parser.HTMLTemplate); ok {
				templates[locationOf(s.Path, t.Expression)] = t
			}
		}
	}
	return templates
}

// templateFuncs returns each function of the package that stands for a
// template, with the template.
func templateFuncs(pkg *packages.Package, templates map[location]*parser.HTMLTemplate) iter.Seq2[*ast.FuncDecl, *parser.HTMLTemplate] {
	return func(yield func(*ast.FuncDecl, *parser.HTMLTemplate) bool) {
		for _, file := range pkg.Syntax {
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok {
					continue
				}
				t, ok := templates[funcLocation(pkg, fn)]
				if ok && !yield(fn, t) {
					return
				}
			}
		}
	}
}

// funcLocation returns the place of a function's declaration in the terms
// of a template's location: its receiver's parenthesis, or its name.
func funcLocation(pkg *packages.Package, fn *ast.FuncDecl) location {
	start := fn.Name.Pos()
	if fn.Recv != nil {
		start = fn.Recv.Opening
	}
	pos := pkg.Fset.Position(start)
	return location{path: pos.Filename, line: pos.Line, col: pos.Column}
}

// newFunctionDecl describes a template's checked function: each piece's
// text from its syntax, each type from the checker.
func newFunctionDecl(pkg *packages.Package, fn *ast.FuncDecl, checked *types.Signature, isTempl bool) FunctionDecl {
	sig := FunctionDecl{
		Name:     fn.Name.Name,
		PkgPath:  pkg.PkgPath,
		IsTempl:  isTempl,
		Generic:  checked.TypeParams().Len() > 0 || checked.RecvTypeParams().Len() > 0,
		Imports:  collectImportsInFuncDecl(pkg, fn),
		Receiver: nil,
		Params:   nil,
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
		params = append(params, Param{Name: name, Type: Type{Type: checkedType(len(params)), Fragment: sourceText(fset, field.Type), Results: nil}})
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

// collectImportsInFuncDecl returns the imports named by a function's receiver,
// type parameters, parameters and results, sorted by path, then name.
//
//	func page(lv bennu.Ctx, at Time)
//	             ^^^^^         ^^^^
//	             the import of bennu, and the dot import of time
func collectImportsInFuncDecl(pkg *packages.Package, fn *ast.FuncDecl) []ImportReference {
	nodes := []ast.Node{fn.Type}
	if fn.Recv != nil {
		nodes = append(nodes, fn.Recv)
	}
	return collectImportsInNodes(pkg, nodes...)
}

// collectImportsInNodes returns the imports that the nodes name, sorted by path, then
// name. A name of another package without a package before it comes from a
// dot import.
func collectImportsInNodes(pkg *packages.Package, nodes ...ast.Node) []ImportReference {
	seen := map[ImportReference]bool{}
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
				seen[ImportReference{Name: name, Path: obj.Imported().Path()}] = true
			default:
				if from := obj.Pkg(); from != nil && from != pkg.Types {
					seen[ImportReference{Name: ".", Path: from.Path()}] = true
				}
			}
		}
		return true
	}
	for _, n := range nodes {
		ast.Inspect(n, visit)
	}
	imports := slices.Collect(maps.Keys(seen))
	slices.SortFunc(imports, func(a, b ImportReference) int {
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
func compileErrors(pkg *packages.Package, files []TemplFile) []error {
	inTemplFile := func(path string) bool {
		return slices.ContainsFunc(files, func(s TemplFile) bool { return s.Path == path })
	}
	var errs []error
	for _, e := range pkg.Errors {
		if e.Kind == packages.ParseError && slices.ContainsFunc(files, func(s TemplFile) bool { return strings.HasPrefix(e.Pos, s.Path+":") }) {
			errs = append(errs, packageError(e))
		}
	}
	for i := 0; i < len(pkg.TypeErrors); {
		end := i + 1
		for end < len(pkg.TypeErrors) && strings.HasPrefix(pkg.TypeErrors[end].Msg, "\t") {
			end++
		}
		group := pkg.TypeErrors[i:end]
		i = end
		// TODO(bilus): This is a hack.
		if isUnusedImport(group[0].Msg) {
			continue
		}
		if !slices.ContainsFunc(group, func(e types.Error) bool { return inTemplFile(e.Fset.Position(e.Pos).Filename) }) {
			continue
		}
		for _, e := range group {
			errs = append(errs, generr.NewGoError(e.Fset.Position(e.Pos), "%s", e.Msg))
		}
	}
	return errs
}

// packageError returns a parse error of go/packages, whose position is
// text, as an error at its position.
//
//	/abs/page.templ:6:8
func packageError(e packages.Error) error {
	rest, col, ok := cutNumber(e.Pos)
	if !ok {
		return fmt.Errorf("%s: %s", e.Pos, e.Msg)
	}
	file, line, ok := cutNumber(rest)
	if !ok {
		return fmt.Errorf("%s: %s", e.Pos, e.Msg)
	}
	return generr.NewGoError(token.Position{Filename: file, Offset: 0, Line: line, Column: col}, "%s", e.Msg)
}

// cutNumber splits text:N into text and N.
func cutNumber(s string) (string, int, bool) {
	i := strings.LastIndex(s, ":")
	if i < 0 {
		return s, 0, false
	}
	n, err := strconv.Atoi(s[i+1:])
	if err != nil {
		return s, 0, false
	}
	return s[:i], n, true
}

// isUnusedImport reports whether a compile error's text is the one for an
// unused import, with or without a name of its own.
//
//	"time" imported and not used
//	"strings" imported as str and not used
func isUnusedImport(msg string) bool {
	return strings.Contains(msg, " imported") && strings.HasSuffix(msg, " and not used")
}
