// Package scope stores template symbol tables, pairing the names in template code with types and paths.
package scope

import (
	"slices"
	"strconv"

	"github.com/bilus/bennu/internal/_sugar2/path"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

// Kind identifies what sort of name appears in template code.
type Kind int

const (
	Param Kind = iota // a template parameter other than ctx or state
	State             // the state held in the second template parameter
	Ctx               // a bennu.Ctx supplied as the first template parameter or declared by the sugar
)

// Symbol stores a template code name and its type, plus the path for building the id when the symbol is a ctx.
type Symbol struct {
	Name   string
	Kind   Kind
	Type   gosrc.TypeRef
	Path   path.Path // a ctx symbol's state access path, or nil for the template's own ctx
	Target string    // the expression recorded by Target under the path's id, for a ctx declared by the sugar

	Undeclared bool // a symbol created by the sugar whose declaration has yet to be written
}

// Scope stores a template node's declared symbols and its enclosing scope.
type Scope struct {
	up       *Scope
	symbols  []Symbol // in declaration order
	contexts int      // the root scope's count of contexts declared so far
	form     string   // the form's for expression, kept as written, when this is a form scope
	isForm   bool
}

// NewForm creates a scope for a form's children within the enclosing scope. It saves
// the form's for expression exactly as written and declares no names.
func NewForm(up *Scope, field string) *Scope {
	return &Scope{up: up, form: field, isForm: true}
}

// Form returns the innermost enclosing form's for expression, or false if there is no enclosing form.
func (s *Scope) Form() (string, bool) {
	for sc := s; sc != nil; sc = sc.up {
		if sc.isForm {
			return sc.form, true
		}
	}
	return "", false
}

// NewTemplate declares a live template's parameters: ctx first, then state.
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

// Lookup searches this scope and its enclosing scopes for a symbol with the given name.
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

// Find searches this scope and its enclosing scopes for the first symbol matching the predicate.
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

// Context returns a predicate matching the ctx symbol used to build the path's id.
func Context(p path.Path) func(Symbol) bool {
	return func(sym Symbol) bool { return sym.Kind == Ctx && slices.Equal(sym.Path, p) }
}

// Walk calls fn on this scope, then on its enclosing scopes from innermost to outermost.
func (s *Scope) Walk(fn func(sc *Scope)) {
	for sc := s; sc != nil; sc = sc.up {
		fn(sc)
	}
}

// Symbols returns only this scope's symbols, ordered by declaration.
func (s *Scope) Symbols() []Symbol {
	return s.symbols
}

// Declare adds and returns a symbol in this scope. An unnamed ctx belongs to the sugar, so it
// receives the template's next _lv name and is marked as needing a declaration.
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

// Root returns the outermost scope, which belongs to the template.
func (s *Scope) Root() *Scope {
	for s.up != nil {
		s = s.up
	}
	return s
}

// Up returns outer scope.
func (s *Scope) Up() *Scope {
	if s.up == nil {
		return s
	}
	return s.up
}
