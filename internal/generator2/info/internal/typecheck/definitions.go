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
	// Type is zero for a class or style attribute, which holds a list.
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
	err         error
}

// ParseDefinitions type checks each template's body.
func (d *Declarations) ParseDefinitions() (*Definitions, error) {
	if d.err != nil {
		return nil, fmt.Errorf("the declarations have compile errors: %w", d.err)
	}
	defs := &Definitions{expressions: map[*parser.Expression]Expression{}, err: nil}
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
	// The caller reads compile errors from Err.
	if defs.err = errors.Join(errs...); len(errs) > 0 {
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
			exprs = append(exprs, bodyExpression{expr: &n.Expression, kind: 0})
		case *parser.Element:
			exprs = append(exprs, attributeExpressions(n)...)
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

// attributeExpressions returns the expressions of an element's attributes,
// in the order of the markup.
//
//	<button title={ c.Label } phx-click={ c.Inc }>+</button>    c.Label, c.Inc
func attributeExpressions(el *parser.Element) []bodyExpression {
	var exprs []bodyExpression
	for _, a := range el.Attributes {
		ea, ok := a.(*parser.ExpressionAttribute)
		if !ok {
			continue
		}
		// A URL and a script hold one value each, as any other value does.
		kind := valueExpression
		// A name that bennu refuses holds a value here; the caller
		// reports it.
		switch written, _ := KindOfAttribute(el, ea); written {
		case EventAttribute:
			kind = handlerExpression
		case ClassAttribute:
			kind = classExpression
		case StyleAttribute:
			kind = styleExpression
		case ValueAttribute, URLAttribute, ScriptAttribute:
		}
		exprs = append(exprs, bodyExpression{expr: &ea.Expression, kind: kind})
	}
	return exprs
}

// bodyExpression is an expression that the type check file holds in a
// template's body.
type bodyExpression struct {
	expr *parser.Expression
	kind expressionKind
}

// expressionKind decides the statement that holds an expression in the
// check file.
type expressionKind int

const (
	// valueExpression is one value, alone or with an error.
	valueExpression expressionKind = iota
	// handlerExpression is the expression of a phx- attribute.
	handlerExpression
	// classExpression is a class attribute's list of items.
	classExpression
	// styleExpression is a style attribute's list of values.
	styleExpression
)

// isList reports whether the expression is a list, which has no type of
// its own.
func (e bodyExpression) isList() bool {
	return e.kind == classExpression || e.kind == styleExpression
}

// isStatement reports whether the body holds the expression as a statement
// of its own. A handler may be a call without a value, which Go accepts as
// a statement alone; every other expression must have a value.
//
//	c.Inc(lv)      c.Inc(lv)
//	c.Inc          _ = c.Inc
func (e bodyExpression) isStatement() bool {
	if e.kind != handlerExpression {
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
		expr, ok := unwrapExpression(stmt, exprs[i])
		if !ok {
			continue
		}
		checked, ok := pkg.TypesInfo.Types[expr]
		if !ok || checked.Type == nil {
			continue
		}
		var typ Type
		if !exprs[i].isList() {
			typ = typeOf(pkg, checked.Type)
		}
		e := exprs[i].expr
		d.expressions[e] = Expression{
			Type:    typ,
			Imports: collectImportsInNodes(pkg, expr),
			Func:    declared.lookupNamed(pkg, expr),
		}
	}
}

// typeOf returns the type with its text in the package's own code, and
// with the parts of a call's results.
func typeOf(pkg *packages.Package, t types.Type) Type {
	typ := Type{Type: t, Fragment: types.TypeString(t, types.RelativeTo(pkg.Types)), Results: nil}
	if results, ok := t.(*types.Tuple); ok {
		for v := range results.Variables() {
			typ.Results = append(typ.Results, typeOf(pkg, v.Type()))
		}
	}
	return typ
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
