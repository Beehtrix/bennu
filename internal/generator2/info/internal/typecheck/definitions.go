package typecheck

import (
	"errors"
	"fmt"
	"go/ast"
	goparser "go/parser"
	"go/scanner"
	"go/token"
	"go/types"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"golang.org/x/tools/go/packages"

	"github.com/bilus/bennu/internal/generator2/internal/generr"
)

// Expression is an expression in a template's body.
type Expression struct {
	// Type is zero for a class or style attribute, which holds a list.
	Type Type
	// Imports are the imports that the expression uses, sorted by path, name.
	Imports []ImportReference
	// Func is the declaration of the function or method that the
	// expression names, nil for any other expression.
	Func *FunctionDecl
}

// Definitions holds the checked bodies of templates.
type Definitions struct {
	expressions map[*parser.Expression]Expression
}

// ParseDefinitions checks each template's body: its expressions' text, then their types.
func (d *Declarations) ParseDefinitions() (*Definitions, error) {
	// The check file holds each expression as Go code, so one text that is
	// no Go breaks the whole file.
	if errs := validateSyntax(d.sources); len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	defs := &Definitions{expressions: map[*parser.Expression]Expression{}}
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
			defs.addExpressions(checked, declared, d.templates, fn, t)
		}
		errs = append(errs, compileErrors(checked, d.sources)...)
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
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
		s, ok := d.findSource(path)
		if !ok {
			continue
		}
		hasTemplates = true
		// ParseDefinitions has reported each expression that is no Go.
		file, err := goparser.ParseFile(pkg.Fset, path, buildCheckFileSource(s, true /* include definitions */),
			goparser.SkipObjectResolution)
		if err != nil {
			return nil, fmt.Errorf("internal error: the type check file of %s: %w", s.Path, err)
		}
		files[i] = file
	}
	if !hasTemplates {
		return nil, nil
	}
	checkedPackage := &packages.Package{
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
				checkedPackage.TypeErrors = append(checkedPackage.TypeErrors, e)
			}
		},
	}
	if pkg.Module != nil && pkg.Module.GoVersion != "" {
		conf.GoVersion = "go" + pkg.Module.GoVersion
	}
	// The errors arrive through conf.Error, and a package with errors
	// still has the types of its correct parts.
	checkedPackage.Types, _ = conf.Check(pkg.PkgPath, pkg.Fset, files, checkedPackage.TypesInfo)
	return checkedPackage, nil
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

// validateSyntax validates the syntax of expressions of each .templ source
// file.
func validateSyntax(sources []Source) []error {
	var errs []error
	for _, s := range sources {
		for _, n := range s.Tree.Nodes {
			var exprs []uncheckedExpression
			switch n := n.(type) {
			case *parser.HTMLTemplate:
				exprs = collectExpressions(n)
			case *parser.CSSTemplate:
				exprs = cssExpressions(n)
			}
			for _, e := range exprs {
				if err := e.validateSyntax(s.Path); err != nil {
					errs = append(errs, err)
				}
			}
		}
	}
	return errs
}

// collectExpressions returns the expressions in a template, in the order they appear.
//
//	<p>{ c.Count }</p>    c.Count
//
// TODO(bilus): Type-check all types of expressions, with a function body that
// repeats the template's branches, loops and code blocks.
func collectExpressions(t *parser.HTMLTemplate) []uncheckedExpression {
	exprs, flat := collectExpressionsInNodes(t.Children)
	if !flat {
		return nil
	}
	return exprs
}

// collectExpressionsInNodes returns the expression the nodes contain, in the order they
// appear,
func collectExpressionsInNodes(nodes []parser.Node) ([]uncheckedExpression, bool) {
	var exprs []uncheckedExpression
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.Text, *parser.Whitespace, *parser.DocType, *parser.HTMLComment:
		case *parser.TemplElementExpression:
			exprs = append(exprs, uncheckedExpression{expr: &n.Expression, kind: elementExpression})
		case *parser.StringExpression:
			exprs = append(exprs, uncheckedExpression{expr: &n.Expression, kind: 0})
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
func attributeExpressions(el *parser.Element) []uncheckedExpression {
	var exprs []uncheckedExpression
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
		exprs = append(exprs, uncheckedExpression{expr: &ea.Expression, kind: kind})
	}
	return exprs
}

// cssExpressions returns the expressions of a css declaration's properties,
// which the check file holds as values.
//
//	css bar(px int) { width: { fmt.Sprintf("%dpx", px) }; }    fmt.Sprintf("%dpx", px)
func cssExpressions(n *parser.CSSTemplate) []uncheckedExpression {
	var exprs []uncheckedExpression
	for _, p := range n.Properties {
		if e, ok := p.(*parser.ExpressionCSSProperty); ok && e.Value != nil {
			exprs = append(exprs, uncheckedExpression{expr: &e.Value.Expression, kind: valueExpression})
		}
	}
	return exprs
}

// uncheckedExpression is an expression in a template's source, before the type check.
type uncheckedExpression struct {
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
	// elementExpression is the expression of a template element, a call such as
	// @cellPanel(lv, &b.Left) or a component value such as @comp.
	elementExpression
)

// isList reports whether the expression is a list, which has no type of
// its own.
func (e uncheckedExpression) isList() bool {
	return e.kind == classExpression || e.kind == styleExpression
}

// isStatement reports whether the body holds the expression as a statement
// of its own. A handler or a template's call may be a call without a value,
// which Go accepts as a statement alone; every other expression must have a
// value. The check file declares a template without a result.
//
//	c.Inc(lv)                 c.Inc(lv)
//	c.Inc                     _ = c.Inc
//	cellPanel(lv, &b.Left)    cellPanel(lv, &b.Left)
func (e uncheckedExpression) isStatement() bool {
	if e.kind != handlerExpression && e.kind != elementExpression {
		return false
	}
	parsed, err := goparser.ParseExpr(e.expr.Value)
	if err != nil {
		return false
	}
	_, call := parsed.(*ast.CallExpr)
	return call
}

// validateSyntax returns an error for an expression that is empty, that is no
// Go, or that ends in a // comment, and nil for any other. A list of classes
// or styles gets the last check alone.
//
//	{ }                  an expression in braces is empty
//	{ c. }               expected selector or type assertion, found the closing brace
//	{ c.Count // note    a // comment after a value breaks the expression
//	}
func (e uncheckedExpression) validateSyntax(path string) error {
	at := locationOf(path, *e.expr)
	// The line directive gives each position in the templ file's terms, as
	// the check file does.
	src := at.lineDirective() + e.expr.Value
	last, hasValue := lastToken(src)
	// Go ends a // comment at the line's end, so the code that the check
	// file and templ write after the value becomes part of the comment.
	if hasValue && last.tok == token.COMMENT && strings.HasPrefix(last.lit, "//") {
		return generr.NewGoError(last.pos, "a // comment after a value breaks the expression: move it before the value")
	}
	// A list of classes or styles holds several items, or none, so it is no
	// single expression.
	if e.isList() {
		return nil
	}
	if !hasValue {
		return generr.NewGoError(token.Position{Filename: at.path, Offset: 0, Line: at.line, Column: at.col}, "an expression in braces is empty")
	}
	_, err := goparser.ParseExprFrom(token.NewFileSet(), "", src, goparser.SkipObjectResolution)
	if err == nil {
		return nil
	}
	var list scanner.ErrorList
	if !errors.As(err, &list) || len(list) == 0 {
		return fmt.Errorf("%s: %w", at, err)
	}
	// Go's parser reaches the end of the text where templ's closing brace
	// stands.
	first := list[0]
	return generr.NewGoError(first.Pos, "%s", strings.ReplaceAll(first.Msg, "'EOF'", "the closing brace"))
}

// scannedToken is a token of an expression's text, at its place in the
// templ file.
type scannedToken struct {
	pos token.Position
	tok token.Token
	lit string
}

// lastToken returns the last token of a text that starts with a line
// directive, and false for a text without a token other than comments.
func lastToken(src string) (scannedToken, bool) {
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(src))
	var s scanner.Scanner
	s.Init(file, []byte(src), nil, scanner.ScanComments)
	var last scannedToken
	hasValue := false
	for {
		pos, tok, lit := s.Scan()
		switch {
		case tok == token.EOF:
			return last, hasValue
		case pos == file.Pos(0):
			// The line directive itself.
			continue
		case tok == token.SEMICOLON && lit == "\n":
			// Go adds a semicolon at the end of a line.
			continue
		}
		last = scannedToken{pos: fset.Position(pos), tok: tok, lit: lit}
		hasValue = hasValue || tok != token.COMMENT
	}
}

// addExpressions records an expression in the template.
func (d *Definitions) addExpressions(pkg *packages.Package, declared declaringPackages, templates map[location]*parser.HTMLTemplate, fn *ast.FuncDecl, t *parser.HTMLTemplate) {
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
		named := expr
		// A template call names its callee in the function it calls.
		if call, ok := expr.(*ast.CallExpr); ok && exprs[i].kind == elementExpression {
			named = call.Fun
		}
		e := exprs[i].expr
		d.expressions[e] = Expression{
			Type:    typ,
			Imports: collectImportsInNodes(pkg, expr),
			Func:    declared.lookupNamed(pkg, named, templates),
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
func (d declaringPackages) lookupNamed(pkg *packages.Package, e ast.Expr, templates map[location]*parser.HTMLTemplate) *FunctionDecl {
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
				_, isTempl := templates[funcLocation(declaring, fn)]
				found := newFunctionDecl(declaring, fn, obj.Signature(), isTempl)
				return &found
			}
		}
	}
	return nil
}
