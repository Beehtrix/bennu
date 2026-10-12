// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc

import (
	"fmt"
	"go/printer"
	"go/token"
	"strconv"
	"strings"

	goast "go/ast"
	goparser "go/parser"
)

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
