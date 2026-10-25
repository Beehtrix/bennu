// Package scope holds a template's symbol tables: the names its code uses, with their types and paths.
package scope

import (
	"slices"
	"strconv"

	"github.com/bilus/bennu/internal/_sugar2/path"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

// Kind distinguishes the kinds of names used in template code.
type Kind int

const (
	Param Kind = iota // a template parameter besides ctx and state
	State             // the second template parameter, which holds the state
	Ctx               // a bennu.Ctx from the first template parameter or a context declared by the sugar
)

// Symbol holds a name and type from template code; for a ctx, it also holds the path used to build the id.
type Symbol struct {
	Name   string
	Kind   Kind
	Type   gosrc.TypeRef
	Path   path.Path // the state access path for a ctx symbol; nil for the template's own ctx
	Target string    // for a ctx the sugar declares: the expression Target records under the path's id

	Undeclared bool // the sugar created the symbol and has not written its declaration yet
}

// Scope holds the symbols declared by a template node and its enclosing scope.
type Scope struct {
	up       *Scope
	symbols  []Symbol // ordered by declaration
	contexts int      // the contexts declared so far, counted by the root scope
}

// NewTemplate declares the parameters of a live template, with ctx first and state second.
func NewTemplate(params []gosrc.Param) *Scope {
	s := &Scope{}
	for i, p := range params {
		kind := Param
		switch {
		case i == 0 && templsrc.IsCtx(p):
			kind = Ctx
		case i == 1:
			kind = State
		}
		s.symbols = append(s.symbols, Symbol{Name: p.Name, Kind: kind, Type: p.Type})
	}
	return s
}

// Lookup finds a named symbol in this scope or an enclosing scope.
func (s *Scope) Lookup(name string) (Symbol, bool) {
	for sc := s; sc != nil; sc = sc.up {
		for _, sym := range sc.symbols {
			if sym.Name == name {
				return sym, true
			}
		}
	}
	return Symbol{}, false
}

// Find returns the first symbol the predicate accepts, in this scope or an enclosing scope.
func (s *Scope) Find(pred func(Symbol) bool) (Symbol, bool) {
	for sc := s; sc != nil; sc = sc.up {
		for _, sym := range sc.symbols {
			if pred(sym) {
				return sym, true
			}
		}
	}
	return Symbol{}, false
}

// Context is the predicate for the ctx symbol that builds the path's id.
func Context(p path.Path) func(Symbol) bool {
	return func(sym Symbol) bool { return sym.Kind == Ctx && slices.Equal(sym.Path, p) }
}

// Walk calls fn for this scope and then for each enclosing scope, innermost first.
func (s *Scope) Walk(fn func(sc *Scope)) {
	for sc := s; sc != nil; sc = sc.up {
		fn(sc)
	}
}

// Symbols returns the scope's own symbols, in declaration order.
func (s *Scope) Symbols() []Symbol {
	return s.symbols
}

// Declare adds a symbol to the scope and returns it. A ctx without a name is the sugar's own:
// it gets the template's next _lv name and needs a declaration.
func (s *Scope) Declare(sym Symbol) Symbol {
	if sym.Kind == Ctx && sym.Name == "" {
		root := s.Root()
		root.contexts++
		sym.Name = "_lv_" + strconv.Itoa(root.contexts)
		sym.Undeclared = true
	}
	s.symbols = append(s.symbols, sym)
	return sym
}

// Root returns the template's scope, the outermost one.
func (s *Scope) Root() *Scope {
	for s.up != nil {
		s = s.up
	}
	return s
}
