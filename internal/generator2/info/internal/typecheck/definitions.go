package typecheck

import (
	"errors"
	"fmt"
	"go/ast"
	goparser "go/parser"
	"go/types"
	"slices"

	parser "github.com/a-h/templ/parser/v2"
	"golang.org/x/tools/go/packages"
)

// Expression is an expression in a template's body.
type Expression struct {
	Type Type
	// Imports are the imports that the expression uses, sorted by path, name.
	Imports []Import
}

// Definitions holds the checked bodies of templates.
type Definitions struct {
	expressions map[*parser.Expression]Expression
	err         error
}

// ParseDefinitions type checks each template's body.
func (d *Declarations) ParseDefinitions() (*Definitions, error) {
	if d.err != nil {
		return nil, fmt.Errorf("the declarations have compile errors: %w", d.err)
	}
	defs := &Definitions{expressions: map[*parser.Expression]Expression{}}
	var errs []error
	for _, pkg := range d.pkgs {
		checked, err := d.checkDefinitions(pkg)
		if err != nil {
			return nil, err
		}
		if checked == nil {
			continue
		}
		for fn, t := range templateFuncs(checked, d.templates) {
			defs.addExpressions(checked, fn, t)
		}
		errs = append(errs, compileErrors(checked, d.sources)...)
	}
	if defs.err = errors.Join(errs...); defs.err != nil {
		return defs, nil
	}
	for at, t := range d.templates {
		for _, e := range collectExpressions(t) {
			if _, ok := defs.expressions[e]; !ok {
				return nil, fmt.Errorf("%s:%d: internal error: the type check gives no type for the expression %s", at.path, e.Range.From.Line+1, e.Value)
			}
		}
	}
	return defs, nil
}

// LookupExpression returns information about the expression.
func (d *Definitions) LookupExpression(e *parser.Expression) (Expression, bool) {
	checked, ok := d.expressions[e]
	return checked, ok
}

// Err returns the compile errors of the templates' bodies as one error, in
// the compiler's order and with the compiler's text, or nil.
func (d *Definitions) Err() error {
	return d.err
}

// checkDefinitions type checks a package again, in memory, with the bodies
// of its templates. The packages that it imports stay as loaded. It returns
// nil for a package without a templ file.
func (d *Declarations) checkDefinitions(pkg *packages.Package) (*packages.Package, error) {
	if len(pkg.Syntax) != len(pkg.CompiledGoFiles) {
		return nil, fmt.Errorf("internal error: the package %s has %d files and %d syntax trees", pkg.PkgPath, len(pkg.CompiledGoFiles), len(pkg.Syntax))
	}
	files := slices.Clone(pkg.Syntax)
	hasTemplates := false
	for i, path := range pkg.CompiledGoFiles {
		s, ok := d.checkFiles[path]
		if !ok {
			continue
		}
		hasTemplates = true
		// templ's parser has already parsed each expression as Go.
		file, err := goparser.ParseFile(pkg.Fset, path, buildCheckFileSource(s, true), goparser.SkipObjectResolution)
		if err != nil {
			return nil, fmt.Errorf("internal error: the type check file of %s: %w", s.Path, err)
		}
		files[i] = file
	}
	if !hasTemplates {
		return nil, nil
	}
	checked := &packages.Package{
		PkgPath: pkg.PkgPath,
		Fset:    pkg.Fset,
		Syntax:  files,
		TypesInfo: &types.Info{
			Types: map[ast.Expr]types.TypeAndValue{},
			Defs:  map[*ast.Ident]types.Object{},
			Uses:  map[*ast.Ident]types.Object{},
		},
	}
	conf := types.Config{
		Importer: loadedImporter(pkg.Imports),
		Sizes:    pkg.TypesSizes,
		Error: func(err error) {
			if e, ok := err.(types.Error); ok {
				checked.TypeErrors = append(checked.TypeErrors, e)
			}
		},
	}
	if pkg.Module != nil && pkg.Module.GoVersion != "" {
		conf.GoVersion = "go" + pkg.Module.GoVersion
	}
	// The errors arrive through conf.Error, and a package with errors
	// still has the types of its correct parts.
	checked.Types, _ = conf.Check(pkg.PkgPath, pkg.Fset, files, checked.TypesInfo)
	return checked, nil
}

// loadedImporter resolves an import path to the loaded package's types.
type loadedImporter map[string]*packages.Package

func (l loadedImporter) Import(path string) (*types.Package, error) {
	if path == "unsafe" {
		return types.Unsafe, nil
	}
	pkg, ok := l[path]
	if !ok || pkg.Types == nil {
		return nil, fmt.Errorf("the package %s is not loaded", path)
	}
	return pkg.Types, nil
}

// collectExpressions returns the expressions in a template, in the order they appear.
//
//	<p>{ c.Count }</p>    c.Count
//
// TODO(bilus): Type-check all types of expressions, with a function body that
// repeats the template's branches, loops and code blocks.
func collectExpressions(t *parser.HTMLTemplate) []*parser.Expression {
	exprs, flat := collectExpressionsInNodes(t.Children)
	if !flat {
		return nil
	}
	return exprs
}

// collectExpressionsInNodes returns the expression the nodes contain, in the order they
// appear,
func collectExpressionsInNodes(nodes []parser.Node) ([]*parser.Expression, bool) {
	var exprs []*parser.Expression
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.Text, *parser.Whitespace, *parser.DocType, *parser.HTMLComment, *parser.TemplElementExpression:
		case *parser.StringExpression:
			exprs = append(exprs, &n.Expression)
		case *parser.Element:
			below, flat := collectExpressionsInNodes(n.Children)
			if !flat {
				return nil, false
			}
			exprs = append(exprs, below...)
		default:
			return nil, false
		}
	}
	return exprs, true
}

// addExpressions records an expression in the template.
func (d *Definitions) addExpressions(pkg *packages.Package, fn *ast.FuncDecl, t *parser.HTMLTemplate) {
	exprs := collectExpressions(t)
	if fn.Body == nil || len(fn.Body.List) != len(exprs) {
		return
	}
	for i, stmt := range fn.Body.List {
		assign, ok := stmt.(*ast.AssignStmt)
		if !ok || len(assign.Rhs) != 1 {
			continue
		}
		checked, ok := pkg.TypesInfo.Types[assign.Rhs[0]]
		if !ok || checked.Type == nil {
			continue
		}
		d.expressions[exprs[i]] = Expression{
			Type:    Type{Type: checked.Type, Fragment: types.TypeString(checked.Type, types.RelativeTo(pkg.Types))},
			Imports: collectImportsInNodes(pkg, assign.Rhs[0]),
		}
	}
}
