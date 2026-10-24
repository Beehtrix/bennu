package sugar2

import (
	"slices"

	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

// symbolKind distinguishes the kinds of names used in template code.
type symbolKind int

const (
	paramSymbol symbolKind = iota // a template parameter besides ctx and state
	stateSymbol                   // the second template parameter, which holds the state
	ctxSymbol                     // a bennu.Ctx
)

// symbol holds a name and type from template code; for a ctx, it also holds the path used to build the id.
type symbol struct {
	name string
	kind symbolKind
	typ  gosrc.TypeRef
	path []pathStep // the state access path for a ctx symbol; nil for the template's own ctx
}

// scope holds the symbols declared by a template node and its enclosing scope.
type scope struct {
	up      *scope
	symbols []symbol // ordered by declaration
}

// newTemplateScope declares the parameters of a live template, with ctx first and state second.
func newTemplateScope(params []gosrc.Param) *scope {
	s := &scope{}
	for i, p := range params {
		kind := paramSymbol
		switch {
		case i == 0 && templsrc.IsCtx(p):
			kind = ctxSymbol
		case i == 1:
			kind = stateSymbol
		}
		s.symbols = append(s.symbols, symbol{name: p.Name, kind: kind, typ: p.Type})
	}
	return s
}

// lookup finds a named symbol in this scope or an enclosing scope.
func (s *scope) lookup(name string) (symbol, bool) {
	for sc := s; sc != nil; sc = sc.up {
		for _, sym := range sc.symbols {
			if sym.name == name {
				return sym, true
			}
		}
	}
	return symbol{}, false
}

// context finds the ctx symbol for building the path's id in this scope or an enclosing scope.
func (s *scope) context(path []pathStep) (symbol, bool) {
	for sc := s; sc != nil; sc = sc.up {
		for _, sym := range sc.symbols {
			if sym.kind == ctxSymbol && slices.Equal(sym.path, path) {
				return sym, true
			}
		}
	}
	return symbol{}, false
}
