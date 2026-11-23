package typecheck

import (
	"errors"
	"fmt"
	"go/ast"
	goparser "go/parser"
	"go/token"
	"go/types"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"golang.org/x/tools/go/packages"
)

// Expression is an expression in a template's body.
type Expression struct {
	Type Type
	// Imports are the imports that the expression uses, sorted by path, name.
	Imports []Import
	// Func is the declaration of the function or method that the
	// expression names, nil for any other expression.
	Func *FunctionDecl
}

// Definitions holds the checked bodies of templates.
type Definitions struct {
	expressions map[*parser.Expression]Expression
	sites       map[*parser.Expression]site
	err         error
}

// ParseDefinitions type checks each template's body.
func (d *Declarations) ParseDefinitions() (*Definitions, error) {
	if d.err != nil {
		return nil, fmt.Errorf("the declarations have compile errors: %w", d.err)
	}
	defs := &Definitions{expressions: map[*parser.Expression]Expression{}, sites: map[*parser.Expression]site{}}
	declared := collectDeclared(d.pkgs)
	var errs []error
	for _, pkg := range d.pkgs {
		checked, err := d.checkDefinitions(pkg)
		if err != nil {
			return nil, err
		}
		if checked == nil {
			continue
		}
		declared[checked.Types] = checked
		for fn, t := range templateFuncs(checked, d.templates) {
			defs.addExpressions(checked, declared, fn, t)
		}
		errs = append(errs, compileErrors(checked, d.sources)...)
	}
	if defs.err = errors.Join(errs...); defs.err != nil {
		return defs, nil
	}
	for at, t := range d.templates {
		for _, e := range collectExpressions(t) {
			if _, ok := defs.expressions[e.expr]; !ok {
				return nil, fmt.Errorf("%s:%d: internal error: the type check gives no type for the expression %s", at.path, e.expr.Range.From.Line+1, e.expr.Value)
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

// CheckArgument type checks a body's expression as the one argument of a
// function, and returns the compiler's error at the expression, or nil. It
// reports false for an expression that stands in no checked body.
//
//	c.Count as the argument of livegen.Method[func(bennu.Ctx)]
func (d *Definitions) CheckArgument(e *parser.Expression, function string) (bool, error) {
	at, ok := d.sites[e]
	if !ok {
		return false, nil
	}
	// Both pieces get the expression's place: the function has no place of
	// its own in the templ file.
	directive := at.location.lineDirective()
	call, err := goparser.ParseExprFrom(at.pkg.Fset, at.location.path, directive+function+"("+directive+at.text+")", 0)
	if err != nil {
		return true, fmt.Errorf("internal error: the call of %s: %w", function, err)
	}
	return true, types.CheckExpr(at.pkg.Fset, at.pkg.Types, at.scope, call, nil)
}

// site is the place of a checked expression: its text and location in the
// templ file, and a position inside the function that stands for its
// template.
type site struct {
	pkg      *packages.Package
	scope    token.Pos
	location location
	text     string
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
func collectExpressions(t *parser.HTMLTemplate) []bodyExpression {
	exprs, flat := collectExpressionsInNodes(t.Children)
	if !flat {
		return nil
	}
	return exprs
}

// collectExpressionsInNodes returns the expression the nodes contain, in the order they
// appear,
func collectExpressionsInNodes(nodes []parser.Node) ([]bodyExpression, bool) {
	var exprs []bodyExpression
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.Text, *parser.Whitespace, *parser.DocType, *parser.HTMLComment, *parser.TemplElementExpression:
		case *parser.StringExpression:
			exprs = append(exprs, bodyExpression{expr: &n.Expression})
		case *parser.Element:
			exprs = append(exprs, handlerExpressions(n)...)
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

// handlerExpressions returns the expressions of an element's phx-
// attributes, in the order of the markup.
//
//	<button phx-click={ c.Inc }>+</button>    c.Inc
func handlerExpressions(el *parser.Element) []bodyExpression {
	var exprs []bodyExpression
	for _, a := range el.Attributes {
		if ea, ok := a.(*parser.ExpressionAttribute); ok && strings.HasPrefix(ea.Key.String(), "phx-") {
			exprs = append(exprs, bodyExpression{expr: &ea.Expression, handler: true})
		}
	}
	return exprs
}

// bodyExpression is an expression that the type check file holds in a
// template's body.
type bodyExpression struct {
	expr    *parser.Expression
	handler bool // the expression of a phx- attribute
}

// isStatement reports whether the body holds the expression as a statement
// of its own. A handler may be a call without a value, which Go accepts as
// a statement alone; every other expression must have a value.
//
//	c.Inc(lv)      c.Inc(lv)
//	c.Inc          _ = c.Inc
func (e bodyExpression) isStatement() bool {
	if !e.handler {
		return false
	}
	parsed, err := goparser.ParseExpr(e.expr.Value)
	if err != nil {
		return false
	}
	_, call := parsed.(*ast.CallExpr)
	return call
}

// addExpressions records an expression in the template.
func (d *Definitions) addExpressions(pkg *packages.Package, declared declaringPackages, fn *ast.FuncDecl, t *parser.HTMLTemplate) {
	exprs := collectExpressions(t)
	if fn.Body == nil || len(fn.Body.List) != len(exprs) {
		return
	}
	for i, stmt := range fn.Body.List {
		var written ast.Expr
		switch stmt := stmt.(type) {
		case *ast.AssignStmt:
			if len(stmt.Rhs) != 1 {
				continue
			}
			written = stmt.Rhs[0]
		case *ast.ExprStmt:
			written = stmt.X
		default:
			continue
		}
		checked, ok := pkg.TypesInfo.Types[written]
		if !ok || checked.Type == nil {
			continue
		}
		e := exprs[i].expr
		d.expressions[e] = Expression{
			Type:    Type{Type: checked.Type, Fragment: types.TypeString(checked.Type, types.RelativeTo(pkg.Types))},
			Imports: collectImportsInNodes(pkg, written),
			Func:    declared.lookupNamed(pkg, written),
		}
		path := pkg.Fset.Position(fn.Name.Pos()).Filename
		d.sites[e] = site{pkg: pkg, scope: stmt.Pos(), location: locationOf(path, *e), text: e.Value}
	}
}

// declaringPackages finds a function's declaration by the package that
// declares it.
type declaringPackages map[*types.Package]*packages.Package

// collectDeclared returns the packages and every package that they import,
// each by its checked package.
func collectDeclared(pkgs []*packages.Package) declaringPackages {
	found := declaringPackages{}
	packages.Visit(pkgs, nil, func(pkg *packages.Package) {
		if pkg.Types != nil {
			found[pkg.Types] = pkg
		}
	})
	return found
}

// lookupNamed returns the declaration of the function or method that an
// expression of pkg names. It returns nil for any other expression, and
// for a method of an interface, which has no declaration with a body.
//
//	c.Inc    func (c *Counter) Inc(lv bennu.Ctx)
func (d declaringPackages) lookupNamed(pkg *packages.Package, e ast.Expr) *FunctionDecl {
	var name *ast.Ident
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		name = e
	case *ast.SelectorExpr:
		name = e.Sel
	default:
		return nil
	}
	obj, ok := pkg.TypesInfo.Uses[name].(*types.Func)
	if !ok || obj.Pkg() == nil {
		return nil
	}
	// A method of a generic type is declared once, for every instance.
	obj = obj.Origin()
	declaring, ok := d[obj.Pkg()]
	if !ok || declaring.TypesInfo == nil {
		return nil
	}
	for _, file := range declaring.Syntax {
		if obj.Pos() < file.FileStart || obj.Pos() > file.FileEnd {
			continue
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Pos() == obj.Pos() {
				found := newFunctionDecl(declaring, fn, obj.Signature(), false)
				return &found
			}
		}
	}
	return nil
}
