// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package gosrc parses Go source files to extract information about the types
// and methods.
package gosrc

import (
	"fmt"
	"go/printer"
	"go/token"
	"go/types"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"

	goast "go/ast"
	goparser "go/parser"

	"golang.org/x/tools/go/packages"
)

// TypeRef is a type expression.
type TypeRef struct {
	Text    string
	Pointer bool
	Pkg     string
	Name    string
}

// ParseType parses a type expression, "*pkg.T".
func ParseType(text string) (TypeRef, error) {
	parsed, err := goparser.ParseExpr(text)
	if err != nil {
		return TypeRef{}, fmt.Errorf("%s: %w", text, err)
	}
	return typeRefOf(parsed), nil
}

func typeRefOf(expr goast.Expr) TypeRef {
	ref := TypeRef{Text: types.ExprString(expr)}
	if star, ok := expr.(*goast.StarExpr); ok {
		ref.Pointer = true
		expr = star.X
	}
	switch e := expr.(type) {
	case *goast.Ident:
		ref.Name = e.Name
	case *goast.SelectorExpr:
		if x, ok := e.X.(*goast.Ident); ok {
			ref.Pkg, ref.Name = x.Name, e.Sel.Name
		}
	}
	return ref
}

// Param is a function/method parameter.
type Param struct {
	Name string
	Type TypeRef
}

func newParam(name string, typ TypeRef) Param { return Param{Name: name, Type: typ} }

// String is the parameter as a signature writes it: the name, a space and the type.
func (p Param) String() string { return fmt.Sprintf("%s %s", p.Name, p.Type.Text) }

// Signature contains information about a function's signature.
type Signature struct {
	name   string
	Params []Param
}

func newSignature(name string, params []Param) Signature {
	return Signature{name: name, Params: params}
}

// Package contains information about a Go package, and the directory it was
// parsed from, so a reader of the package's other files needs no second path.
type Package struct {
	// Path is the directory the package was parsed from.
	Path  string
	types map[string]Type
}

func newPackage(path string) Package { return Package{Path: path, types: map[string]Type{}} }

// Type looks up the referenced type. A reference into another package finds
// nothing.
func (p Package) Type(ref TypeRef) (Type, bool) {
	if ref.Pkg != "" || ref.Name == "" {
		return Type{}, false
	}
	t, ok := p.types[ref.Name]
	return t, ok
}

// Type is a named type with its methods and, for a struct, its fields.
type Type struct {
	name           string
	methods        map[string]Signature
	fields         []Field // declaration order keeps a generated file the same on every run
	underlying     string  // stores the declared type behind the name, such as string, or empty
	underlyingPath string  // underlyingPath records the underlying type's package import path, or an empty string
}

func newType(name string) Type { return Type{name: name, methods: map[string]Signature{}} }

// Underlying returns the declared type behind a named type, or empty for a struct.
func (t Type) Underlying() string { return t.underlying }

// UnderlyingPath returns the underlying type's package import path, or an empty string for a type in this package.
func (t Type) UnderlyingPath() string { return t.underlyingPath }

// Method reports a method's signature, and whether the type declares the
// method.
func (t Type) Method(name string) (Signature, bool) {
	sig, ok := t.methods[name]
	return sig, ok
}

func (t *Type) addMethod(sig Signature) { t.methods[sig.name] = sig }

// Field is a struct field. An embedded field has its type's name.
type Field struct {
	Name     string
	Type     TypeRef
	embedded bool
	path     string
	tag      string
}

func newField(name string, typ TypeRef, embedded bool, path, tag string) Field {
	return Field{Name: name, Type: typ, embedded: embedded, path: path, tag: tag}
}

// Tag is the field's tag value for the key, as reflect reads it.
func (f Field) Tag(key string) string { return reflect.StructTag(f.tag).Get(key) }

// Path returns the field type's package import path through pointers or slices, or an empty string for a type in this package.
func (f Field) Path() string { return f.path }

// Field reports a field's declaration, and whether the struct declares the field.
func (t Type) Field(name string) (Field, bool) {
	for _, f := range t.fields {
		if f.Name == name {
			return f, true
		}
	}
	return Field{}, false
}

func (t *Type) addField(f Field) { t.fields = append(t.fields, f) }

// Fields is the struct's fields in declaration order.
func (t Type) Fields() []Field { return slices.Clone(t.fields) }

// Embeds reports whether the struct embeds name, from the package at path, by value.
func (t Type) Embeds(path, name string) bool {
	for _, f := range t.fields {
		if f.embedded && !f.Type.Pointer && f.path == path && f.Type.Name == name {
			return true
		}
	}
	return false
}

// FieldType returns the type at the end of a path of fields from root.
func (p Package) FieldType(root TypeRef, path ...string) (TypeRef, bool) {
	ref := root
	for _, name := range path {
		typ, ok := p.Type(ref)
		if !ok {
			return TypeRef{}, false
		}
		f, found := typ.Field(name)
		if !found {
			return TypeRef{}, false
		}
		ref = f.Type
	}
	return ref, true
}

// DeclaringType returns the type that declares a method of t, through embedded fields.
func (p Package) DeclaringType(t TypeRef, method string) (TypeRef, bool) {
	seen := map[string]bool{}
	level := []TypeRef{t}
	for len(level) > 0 {
		for _, ref := range level {
			seen[ref.Pkg+"."+ref.Name] = true
		}
		var found, next []TypeRef
		fields, unknown := 0, false
		for _, ref := range level {
			typ, ok := p.Type(ref)
			if !ok {
				unknown = true
				continue
			}
			if _, ok := typ.Method(method); ok {
				found = append(found, ref)
			}
			for _, f := range typ.fields {
				if f.Name == method {
					fields++
				}
				if f.embedded && !seen[f.Type.Pkg+"."+f.Type.Name] {
					next = append(next, f.Type)
				}
			}
		}
		switch {
		case len(found) == 1 && fields == 0:
			return found[0], true
		case len(found) > 0 || fields > 0 || unknown:
			return TypeRef{}, false
		}
		level = next
	}
	return TypeRef{}, false
}

// Parse returns the types and methods declared in dir's non-test Go files.
// It loads their import names into names before recording declarations.
// It skips generic types and their methods, but does not apply build constraints.
func Parse(dir string, names *Names) (Package, error) {
	pkgs, err := goparser.ParseDir(token.NewFileSet(), dir, func(fi os.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		return Package{}, fmt.Errorf("gosrc: %w", err)
	}
	imports := map[*goast.File][]Import{}
	var all []Import
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			fileImports, err := importsOf(file)
			if err != nil {
				return Package{}, fmt.Errorf("gosrc: %w", err)
			}
			imports[file] = fileImports
			all = append(all, fileImports...)
		}
	}
	if err := names.Load(dir, all); err != nil {
		return Package{}, err
	}
	found := newPackage(dir)
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				if gen, ok := decl.(*goast.GenDecl); ok {
					found.addTypes(gen, imports[file], names)
					continue
				}
				fn, ok := decl.(*goast.FuncDecl)
				if !ok || fn.Recv == nil || len(fn.Recv.List) != 1 {
					continue
				}
				recv := typeRefOf(fn.Recv.List[0].Type)
				if recv.Name == "" {
					continue
				}
				t, ok := found.types[recv.Name]
				if !ok {
					t = newType(recv.Name)
				}
				t.addMethod(newSignature(fn.Name.Name, paramsOf(fn.Type)))
				found.types[recv.Name] = t
			}
		}
	}
	return found, nil
}

// addTypes records the declaration's types, with a struct's fields and an interface's methods.
func (p Package) addTypes(decl *goast.GenDecl, imports []Import, names *Names) {
	for _, spec := range decl.Specs {
		ts, ok := spec.(*goast.TypeSpec)
		if !ok || ts.TypeParams != nil {
			continue
		}
		t, ok := p.types[ts.Name.Name]
		if !ok {
			t = newType(ts.Name.Name)
		}
		switch ts.Type.(type) {
		case *goast.StructType, *goast.InterfaceType:
		default:
			t.underlying = types.ExprString(ts.Type)
			t.underlyingPath = importPath(pkgName(ts.Type), imports, names, p.Path)
		}
		if it, ok := ts.Type.(*goast.InterfaceType); ok {
			for _, m := range it.Methods.List {
				if ft, ok := m.Type.(*goast.FuncType); ok {
					for _, name := range m.Names {
						t.addMethod(newSignature(name.Name, paramsOf(ft)))
					}
				}
			}
		}
		if st, ok := ts.Type.(*goast.StructType); ok {
			for _, field := range st.Fields.List {
				typ := typeRefOf(field.Type)
				path := importPath(pkgName(field.Type), imports, names, p.Path)
				tag := ""
				if field.Tag != nil {
					tag, _ = strconv.Unquote(field.Tag.Value) // a literal the parser accepted
				}
				if len(field.Names) == 0 {
					t.addField(newField(typ.Name, typ, true, path, tag))
				}
				for _, name := range field.Names {
					t.addField(newField(name.Name, typ, false, path, tag))
				}
			}
		}
		p.types[ts.Name.Name] = t
	}
}

// pkgName finds the import name before the dot in a type expression, looking through pointers, slices and arrays.
func pkgName(expr goast.Expr) string {
	for {
		switch e := expr.(type) {
		case *goast.StarExpr:
			expr = e.X
		case *goast.ArrayType:
			expr = e.Elt
		case *goast.SelectorExpr:
			if x, ok := e.X.(*goast.Ident); ok {
				return x.Name
			}
			return ""
		default:
			return ""
		}
	}
}

// importPath returns the path of the import whose name matches name in dir.
func importPath(name string, imports []Import, names *Names, dir string) string {
	if name == "" {
		return ""
	}
	for _, imp := range imports {
		if names.Name(dir, imp) == name {
			return imp.Path
		}
	}
	return ""
}

// ParseParams reads a parameter list written as text, "a int, b string",
// the form a signature takes outside a Go file.
func ParseParams(list string) ([]Param, error) {
	parsed, err := goparser.ParseExpr(fmt.Sprintf("func(%s){}", list))
	if err != nil {
		return nil, fmt.Errorf("parameters: %w", err)
	}
	return paramsOf(parsed.(*goast.FuncLit).Type), nil
}

// paramsOf lists a function type's parameters, one entry per name, with
// the type printed the way the source writes it.
func paramsOf(fn *goast.FuncType) []Param {
	var params []Param
	for _, field := range fn.Params.List {
		typ := typeRefOf(field.Type)
		for _, name := range field.Names {
			params = append(params, newParam(name.Name, typ))
		}
	}
	return params
}

// Call is a call expression taken apart: the callee and the arguments,
// each as the source writes it.
type Call struct {
	Fun  string
	Args []string
}

func newCall(fun string, args []string) Call { return Call{Fun: fun, Args: args} }

// ParseCall reads a call written as text, and copies its parts without surrounding space.
func ParseCall(expr string) (Call, error) {
	call, fset, err := parseCallExpr(expr)
	if err != nil {
		return Call{}, err
	}
	return callOf(expr, fset, call), nil
}

// parseCallExpr parses a call written as text, with the file set of its positions.
func parseCallExpr(expr string) (*goast.CallExpr, *token.FileSet, error) {
	fset := token.NewFileSet()
	parsed, err := goparser.ParseExprFrom(fset, "", []byte(expr), 0)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", expr, err)
	}
	call, ok := parsed.(*goast.CallExpr)
	if !ok {
		return nil, nil, fmt.Errorf("%s: not a call", expr)
	}
	return call, fset, nil
}

// callOf copies a parsed call's callee and arguments out of its text.
func callOf(expr string, fset *token.FileSet, call *goast.CallExpr) Call {
	var args []string
	for _, arg := range call.Args {
		args = append(args, textOf(expr, fset, arg))
	}
	return newCall(textOf(expr, fset, call.Fun), args)
}

// textOf returns a node's text in its source expression.
func textOf(expr string, fset *token.FileSet, n goast.Node) string {
	return expr[fset.Position(n.Pos()).Offset:fset.Position(n.End()).Offset]
}

// Selector holds the parts of a selector expression, and any & before it.
type Selector struct {
	Path []string // the names before the last dot, like c.Sub
	Sel  string   // the name after the last dot, like Inc
	Ptr  bool     // the expression takes the address, like &c.Sub.Inc
}

func newSelector(path []string, sel string, ptr bool) Selector {
	return Selector{Path: path, Sel: sel, Ptr: ptr}
}

// ParseSelector parses a selector expression written as text, with an optional & and parentheses.
func ParseSelector(expr string) (Selector, error) {
	parsed, err := goparser.ParseExpr(expr)
	if err != nil {
		return Selector{}, fmt.Errorf("%s: %w", expr, err)
	}
	return selectorOf(expr, parsed)
}

// selectorOf reads a parsed expression as a Selector, through parentheses and one &.
func selectorOf(expr string, parsed goast.Expr) (Selector, error) {
	x, ptr := goast.Unparen(parsed), false
	if u, ok := x.(*goast.UnaryExpr); ok && u.Op == token.AND {
		x, ptr = goast.Unparen(u.X), true
	}
	sel, ok := x.(*goast.SelectorExpr)
	if !ok {
		return Selector{}, fmt.Errorf("%s: not a selector", expr)
	}
	var path []string
	for x := goast.Unparen(sel.X); ; {
		switch e := x.(type) {
		case *goast.Ident:
			path = append([]string{e.Name}, path...)
			return newSelector(path, sel.Sel.Name, ptr), nil
		case *goast.SelectorExpr:
			path = append([]string{e.Sel.Name}, path...)
			x = goast.Unparen(e.X)
		default:
			return Selector{}, fmt.Errorf("%s: the operand is not a chain of names", expr)
		}
	}
}

// ReplaceIdent replaces each use of an identifier in a Go expression written as text.
func ReplaceIdent(expr, name, with string) (string, error) {
	fset := token.NewFileSet()
	parsed, err := goparser.ParseExprFrom(fset, "", []byte(expr), 0)
	if err != nil {
		return "", fmt.Errorf("%s: %w", expr, err)
	}
	selected := map[*goast.Ident]bool{}
	var uses []*goast.Ident
	goast.Inspect(parsed, func(n goast.Node) bool {
		switch n := n.(type) {
		case *goast.FuncLit, *goast.CompositeLit, *goast.StructType, *goast.InterfaceType, *goast.FuncType:
			err = fmt.Errorf("%s: %s may have another meaning inside a literal", expr, name)
			return false
		case *goast.SelectorExpr:
			selected[n.Sel] = true
		case *goast.Ident:
			if n.Name == name && !selected[n] {
				uses = append(uses, n)
			}
		}
		return true
	})
	if err != nil {
		return "", err
	}
	var out strings.Builder
	last := 0
	for _, id := range uses {
		at := fset.Position(id.Pos()).Offset
		out.WriteString(expr[last:at])
		out.WriteString(with)
		last = at + len(name)
	}
	out.WriteString(expr[last:])
	return out.String(), nil
}

// Primary holds a primary expression's leading name, the text after it, and any &.
type Primary struct {
	Name string // the leading operand's name, empty for another operand
	Rest string // the formatted text after the name, like .Cell()
	Ptr  bool   // the expression takes the address, like &b.Left
}

func newPrimary(name, rest string, ptr bool) Primary {
	return Primary{Name: name, Rest: rest, Ptr: ptr}
}

// ParsePrimary parses a primary expression written as text, with an optional & and parentheses.
func ParsePrimary(expr string) (Primary, error) {
	fset := token.NewFileSet()
	parsed, err := goparser.ParseExprFrom(fset, "", []byte(expr), 0)
	if err != nil {
		return Primary{}, fmt.Errorf("%s: %w", expr, err)
	}
	x, ptr := goast.Unparen(parsed), false
	if u, ok := x.(*goast.UnaryExpr); ok && u.Op == token.AND {
		x, ptr = goast.Unparen(u.X), true
	}
	var text strings.Builder
	if err := printer.Fprint(&text, fset, x); err != nil {
		return Primary{}, fmt.Errorf("%s: %w", expr, err)
	}
	name := leadingName(x)
	return newPrimary(name, strings.TrimPrefix(text.String(), name), ptr), nil
}

// leadingName returns the name of a primary expression's leading operand, or nothing.
func leadingName(x goast.Expr) string {
	for {
		switch e := x.(type) {
		case *goast.Ident:
			return e.Name
		case *goast.SelectorExpr:
			x = e.X
		case *goast.CallExpr:
			x = e.Fun
		case *goast.IndexExpr:
			x = e.X
		case *goast.IndexListExpr:
			x = e.X
		case *goast.SliceExpr:
			x = e.X
		case *goast.TypeAssertExpr:
			x = e.X
		default:
			return ""
		}
	}
}

// UsesIdent reports whether a Go expression written as text uses an identifier.
func UsesIdent(expr, name string) (bool, error) {
	parsed, err := goparser.ParseExpr(expr)
	if err != nil {
		return false, fmt.Errorf("%s: %w", expr, err)
	}
	fields := map[*goast.Ident]bool{}
	used := false
	goast.Inspect(parsed, func(n goast.Node) bool {
		switch n := n.(type) {
		case *goast.SelectorExpr:
			fields[n.Sel] = true
		case *goast.KeyValueExpr:
			if key, ok := n.Key.(*goast.Ident); ok {
				fields[key] = true
			}
		case *goast.Ident:
			used = used || (n.Name == name && !fields[n])
		}
		return !used
	})
	return used, nil
}

// DeclaredNames lists the top-level names the statements declare with :=, var or const.
func DeclaredNames(stmts string) ([]string, error) {
	parsed, err := goparser.ParseExpr("func() {\n" + stmts + "\n}")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", stmts, err)
	}
	lit, ok := parsed.(*goast.FuncLit)
	if !ok {
		return nil, fmt.Errorf("%s: not a list of statements", stmts)
	}
	var names []string
	add := func(ids ...*goast.Ident) {
		for _, id := range ids {
			if id.Name != "_" {
				names = append(names, id.Name)
			}
		}
	}
	for _, s := range lit.Body.List {
		switch s := s.(type) {
		case *goast.AssignStmt:
			if s.Tok != token.DEFINE {
				continue
			}
			for _, lhs := range s.Lhs {
				if id, ok := lhs.(*goast.Ident); ok {
					add(id)
				}
			}
		case *goast.DeclStmt:
			for _, spec := range s.Decl.(*goast.GenDecl).Specs {
				if v, ok := spec.(*goast.ValueSpec); ok {
					add(v.Names...)
				}
			}
		}
	}
	return names, nil
}

// ParseFor reads the header of a for statement written as text.
func ParseFor(header string) (For, error) {
	src := "func() {\nfor " + header + " {\n}\n}"
	fset := token.NewFileSet()
	parsed, err := goparser.ParseExprFrom(fset, "", []byte(src), 0)
	if err != nil {
		return For{}, fmt.Errorf("for %s: %w", header, err)
	}
	var vars []string
	add := func(exprs ...goast.Expr) {
		for _, e := range exprs {
			if id, ok := e.(*goast.Ident); ok && id.Name != "_" {
				vars = append(vars, id.Name)
			}
		}
	}
	switch s := parsed.(*goast.FuncLit).Body.List[0].(type) {
	case *goast.RangeStmt:
		add(s.Key, s.Value)
		index, value := "", ""
		if id, ok := s.Key.(*goast.Ident); ok && id.Name != "_" {
			index = id.Name
		}
		if id, ok := s.Value.(*goast.Ident); ok && id.Name != "_" {
			value = id.Name
		}
		return newFor(vars, index, value, textOf(src, fset, s.X)), nil
	case *goast.ForStmt:
		if init, ok := s.Init.(*goast.AssignStmt); ok && init.Tok == token.DEFINE {
			add(init.Lhs...)
		}
		return newFor(vars, "", "", ""), nil
	}
	return For{}, fmt.Errorf("for %s: not a loop", header)
}

// For is a parsed for header: the loop's variables and the ranged expression.
type For struct {
	Vars  []string
	Index string // the variable holding the element's index or key, or nothing
	Value string // the variable holding the element, or nothing
	Range string // the ranged expression, or nothing for a three-clause loop
}

func newFor(vars []string, index, value, rangeOf string) For {
	return For{Vars: vars, Index: index, Value: value, Range: rangeOf}
}

// ElemType returns a slice or array's element type, or false for another type.
func ElemType(ref TypeRef) (TypeRef, bool) {
	parsed, err := goparser.ParseExpr(ref.Text)
	if err != nil {
		return TypeRef{}, false
	}
	array, ok := parsed.(*goast.ArrayType)
	if !ok {
		return TypeRef{}, false
	}
	return typeRefOf(array.Elt), true
}

// ParseIf parses an if header and returns the names declared by its init statement.
func ParseIf(header string) (If, error) {
	parsed, err := goparser.ParseExpr("func() {\nif " + header + " {\n}\n}")
	if err != nil {
		return If{}, fmt.Errorf("if %s: %w", header, err)
	}
	s, ok := parsed.(*goast.FuncLit).Body.List[0].(*goast.IfStmt)
	if !ok {
		return If{}, fmt.Errorf("if %s: not an if", header)
	}
	return newIf(definedNames(s.Init)), nil
}

// If holds the names declared by an if header's init statement.
type If struct{ Vars []string }

func newIf(vars []string) If { return If{Vars: vars} }

// definedNames returns names declared by a := statement, excluding the blank identifier _.
func definedNames(stmt goast.Stmt) []string {
	assign, ok := stmt.(*goast.AssignStmt)
	if !ok || assign.Tok != token.DEFINE {
		return nil
	}
	var names []string
	for _, e := range assign.Lhs {
		if id, ok := e.(*goast.Ident); ok && id.Name != "_" {
			names = append(names, id.Name)
		}
	}
	return names
}

// ParseSwitch parses a switch header and returns its declared names.
func ParseSwitch(header string) (Switch, error) {
	parsed, err := goparser.ParseExpr("func() {\nswitch " + header + " {\n}\n}")
	if err != nil {
		return Switch{}, fmt.Errorf("switch %s: %w", header, err)
	}
	switch s := parsed.(*goast.FuncLit).Body.List[0].(type) {
	case *goast.SwitchStmt:
		return newSwitch(definedNames(s.Init)), nil
	case *goast.TypeSwitchStmt:
		return newSwitch(append(definedNames(s.Init), definedNames(s.Assign)...)), nil
	}
	return Switch{}, fmt.Errorf("switch %s: not a switch", header)
}

// Switch holds the names declared by a switch header.
type Switch struct{ Vars []string }

func newSwitch(vars []string) Switch { return Switch{Vars: vars} }

// HasBranch reports whether the statements leave or continue the loop around them.
func HasBranch(stmts string) (bool, error) {
	parsed, err := goparser.ParseExpr("func() {\n" + stmts + "\n}")
	if err != nil {
		return false, fmt.Errorf("%s: %w", stmts, err)
	}
	found := false
	goast.Inspect(parsed.(*goast.FuncLit).Body, func(n goast.Node) bool {
		switch n := n.(type) {
		case *goast.ForStmt, *goast.RangeStmt, *goast.SwitchStmt, *goast.TypeSwitchStmt, *goast.SelectStmt:
			return false
		case *goast.BranchStmt:
			found = found || n.Tok == token.BREAK || n.Tok == token.CONTINUE
		}
		return !found
	})
	return found, nil
}

// HasReturn reports a return among the statements, excluding function literals.
func HasReturn(stmts string) (bool, error) {
	parsed, err := goparser.ParseExpr("func() {\n" + stmts + "\n}")
	if err != nil {
		return false, fmt.Errorf("%s: %w", stmts, err)
	}
	found := false
	goast.Inspect(parsed.(*goast.FuncLit).Body, func(n goast.Node) bool {
		switch n.(type) {
		case *goast.FuncLit:
			return false
		case *goast.ReturnStmt:
			found = true
		}
		return !found
	})
	return found, nil
}

// ParseStringLiteral returns the value of a Go string literal written as text.
func ParseStringLiteral(expr string) (string, error) {
	quoted := strings.HasPrefix(expr, `"`) || strings.HasPrefix(expr, "`")
	value, err := strconv.Unquote(expr)
	if !quoted || err != nil {
		return "", fmt.Errorf("%s is not a string literal", expr)
	}
	return value, nil
}

// Import is an import declaration.
type Import struct {
	Path  string
	Alias string
}

// NewImport builds an import with path and alias. The alias names the import.
// An empty alias uses the package's own name.
func NewImport(path, alias string) Import { return Import{Path: path, Alias: alias} }

// Names stores declared package names by directory and import path, with an
// empty name for a package that failed to load. NewNames returns an empty
// Names, and the zero value is also ready to use. A mutex protects concurrent
// access.
type Names struct {
	mu       sync.Mutex
	declared map[string]map[string]string // directory, then import path; empty means no loaded name
}

func NewNames() *Names { return &Names{} }

// Load reads declared names for imports without aliases, skipping paths
// already recorded for dir. It loads the remaining packages in one go list
// call using dir's module. A package that fails to load gets an empty name,
// so Name falls back to assumedName. If neither dir nor any parent directory
// contains go.mod, Load skips go list: only standard packages could load
// there, and their names follow their paths.
func (n *Names) Load(dir string, imports []Import) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	known := n.declared[dir]
	var paths []string
	for _, imp := range imports {
		if _, ok := known[imp.Path]; ok || imp.Alias != "" || slices.Contains(paths, imp.Path) {
			continue
		}
		paths = append(paths, imp.Path)
	}
	if len(paths) == 0 {
		return nil
	}
	loaded := map[string]string{}
	if inModule(dir) {
		pkgs, err := packages.Load(&packages.Config{Mode: packages.NeedName, Dir: dir}, paths...)
		if err != nil {
			return fmt.Errorf("gosrc: load package names: %w", err)
		}
		for _, pkg := range pkgs {
			loaded[pkg.PkgPath] = pkg.Name
		}
	}
	if n.declared == nil {
		n.declared = map[string]map[string]string{}
	}
	if known == nil {
		known = map[string]string{}
		n.declared[dir] = known
	}
	for _, path := range paths {
		known[path] = loaded[path]
	}
	return nil
}

// inModule checks for go.mod in dir and its parents, starting from dir's
// absolute path. If that path cannot be resolved, it returns true so go list
// can report the problem.
func inModule(dir string) bool {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return true // Let go list report the path error.
	}
	for {
		if _, err := os.Stat(filepath.Join(abs, "go.mod")); err == nil {
			return true
		}
		parent := filepath.Dir(abs)
		if parent == abs {
			return false
		}
		abs = parent
	}
}

// Name returns imp's alias if present, then its loaded package name for dir.
// If neither is available, it returns assumedName for the import path.
func (n *Names) Name(dir string, imp Import) string {
	if imp.Alias != "" {
		return imp.Alias
	}
	n.mu.Lock()
	name := n.declared[dir][imp.Path]
	n.mu.Unlock()
	if name != "" {
		return name
	}
	return assumedName(imp.Path)
}

// assumedName derives a name from an import path using goimports' rules.
// It takes the last element, or the preceding one if the last is a major
// version such as v2. It removes a go- prefix, then stops at the first
// character other than a letter, a digit or _. Thus
// github.com/a-h/templ/parser/v2 gives parser, github.com/dustin/go-humanize
// gives humanize, and gopkg.in/yaml.v3 gives yaml.
func assumedName(importPath string) string {
	name := path.Base(importPath)
	if v, ok := strings.CutPrefix(name, "v"); ok {
		if _, err := strconv.Atoi(v); err == nil && path.Dir(importPath) != "." {
			name = path.Base(path.Dir(importPath)) // Skip the major-version suffix.
		}
	}
	name = strings.TrimPrefix(name, "go-")
	if end := strings.IndexFunc(name, func(r rune) bool {
		return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}); end >= 0 {
		name = name[:end]
	}
	return name
}

// ImportedUnderlying loads the package at path with go/types from dir's module and returns the underlying type of its named declaration.
func ImportedUnderlying(dir, path, name string) (types.Type, error) {
	pkgs, err := packages.Load(&packages.Config{Mode: packages.NeedName | packages.NeedTypes, Dir: dir}, path)
	if err != nil {
		return nil, fmt.Errorf("gosrc: load %s: %w", path, err)
	}
	if len(pkgs) != 1 {
		return nil, fmt.Errorf("gosrc: load %s: %d packages", path, len(pkgs))
	}
	if p := pkgs[0]; len(p.Errors) > 0 || p.Types == nil {
		return nil, fmt.Errorf("gosrc: load %s: %v", path, p.Errors)
	}
	tn, ok := pkgs[0].Types.Scope().Lookup(name).(*types.TypeName)
	if !ok {
		return nil, fmt.Errorf("gosrc: %s declares no type %s", path, name)
	}
	return tn.Type().Underlying(), nil
}

// ParseImports parses the import declarations of a Go source, which needs
// its package clause and nothing past the imports.
func ParseImports(src string) ([]Import, error) {
	f, err := goparser.ParseFile(token.NewFileSet(), "", src, goparser.ImportsOnly)
	if err != nil {
		return nil, fmt.Errorf("imports: %w", err)
	}
	return importsOf(f)
}

// importsOf lists a parsed file's import declarations.
func importsOf(f *goast.File) ([]Import, error) {
	var imports []Import
	for _, spec := range f.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, fmt.Errorf("imports: %w", err)
		}
		alias := ""
		if spec.Name != nil {
			alias = spec.Name.Name
		}
		imports = append(imports, NewImport(path, alias))
	}
	return imports, nil
}
