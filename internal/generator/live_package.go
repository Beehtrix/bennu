// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"errors"
	"fmt"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
	"github.com/bilus/bennu/internal/transform"
)

// livePackage is a directory's Go package and its templ files, as the transforms leave them,
// with each live template parsed and each dispatch table worked out once.
type livePackage struct {
	index     gosrc.PackageIndex // the package names of the directory's imports
	templates templsrc.Package
	live      map[string]liveTempl // the parsed live templates, by name
	tables    []dispatchTable      // state types' tables first
}

func newLivePackage(index gosrc.PackageIndex, templates templsrc.Package, live map[string]liveTempl, tables []dispatchTable) livePackage {
	return livePackage{index: index, templates: templates, live: live, tables: tables}
}

// loadLivePackage scans dir's package and form structs, rewrites its templ files, and analyses them.
func loadLivePackage(dir string, rewrites []transform.RewriteFn) (livePackage, error) {
	index, err := gosrc.NewPackageIndex(dir)
	if err != nil {
		return livePackage{}, fmt.Errorf("%s: %w", dir, err)
	}
	pkg, err := gosrc.Parse(dir, index)
	if err != nil {
		return livePackage{}, fmt.Errorf("%s: %w", dir, err)
	}
	structs, err := formstruct.Read(pkg)
	if err != nil {
		return livePackage{}, fmt.Errorf("%s: %w", dir, err)
	}
	templates, err := templsrc.Load(dir, func(tf *parser.TemplateFile) error {
		for _, rewrite := range rewrites {
			if err := rewrite(tf, pkg, structs); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return livePackage{}, err
	}
	return analyse(dir, index, pkg, structs, templates)
}

// analyse parses each live template, collects its handlers, and works out the package's tables.
func analyse(dir string, index gosrc.PackageIndex, pkg gosrc.Package, structs formstruct.Structs, templates templsrc.Package) (livePackage, error) {
	live := map[string]liveTempl{}
	bindings := map[string][]handlerBinding{}
	for _, f := range templates.Files() {
		for _, t := range f.Templates {
			parsed, err := parseLiveTemplate(t)
			if err != nil {
				return livePackage{}, fmt.Errorf("%s: %w", f.Path, err)
			}
			parsed.slots, err = typedArgSlots(parsed, pkg, structs)
			if err != nil {
				return livePackage{}, fmt.Errorf("%s: template %s: %w", f.Path, t.Name, err)
			}
			if err := checkLoops(parsed, pkg); err != nil {
				return livePackage{}, fmt.Errorf("%s: template %s: %w", f.Path, t.Name, err)
			}
			if err := checkFormIDs(t); err != nil {
				return livePackage{}, fmt.Errorf("%s: template %s: %w", f.Path, t.Name, err)
			}
			if err := checkFormTargets(t, pkg, structs); err != nil {
				return livePackage{}, fmt.Errorf("%s: template %s: %w", f.Path, t.Name, err)
			}
			if bindings[t.Name], err = collectHandlerBindings(parsed, pkg, structs); err != nil {
				return livePackage{}, fmt.Errorf("%s: template %s: %w", f.Path, t.Name, err)
			}
			if err := checkChildren(parsed, templates); err != nil {
				return livePackage{}, fmt.Errorf("%s: %w", f.Path, err)
			}
			live[t.Name] = parsed
		}
	}
	var groups [][]liveTempl
	for _, group := range templates.StateGroups() {
		var parsed []liveTempl
		for _, t := range group {
			parsed = append(parsed, live[t.Name])
		}
		groups = append(groups, parsed)
	}
	recorded, err := recordedBindings(templates.Templates(), bindings)
	if err != nil {
		return livePackage{}, fmt.Errorf("%s: %w", dir, err)
	}
	states, err := stateTables(groups, bindings, recorded)
	if err != nil {
		return livePackage{}, fmt.Errorf("%s: %w", dir, err)
	}
	return newLivePackage(index, templates, live, append(states, receiverTables(groups, recorded)...)), nil
}

// checkChildren rejects children for a callee without a template in the package.
func checkChildren(t liveTempl, templates templsrc.Package) error {
	for _, c := range componentSlots(t.slots) {
		if _, ok := templates.Lookup(c.callee); c.children && !ok {
			return fmt.Errorf("template %s: @%s: children are not supported yet for a callee without a template in the package", t.Name, c.callee)
		}
	}
	return nil
}

// checkFormTargets checks each for target outside a loop, with handlers or without.
func checkFormTargets(t templsrc.Template, pkg gosrc.Package, structs formstruct.Structs) error {
	lv, ok := t.Lv()
	if !ok {
		return nil
	}
	state, err := t.State()
	if err != nil {
		return nil // a template without a state has no field for a form
	}
	for _, expr := range formTargets(t.Node.Children) {
		target, err := formTargetOf(expr, lv)
		if err != nil || target.receiver != state.Name {
			continue // the handlers' checks report these
		}
		if _, _, err := formTypeOf(state, pkg, structs, fieldPath(target.field)); err != nil {
			return fmt.Errorf("for={ %s.%s }: %w", target.receiver, target.field, err)
		}
	}
	return nil
}

// formTargetOf reads the target of a form's for: a livegen.For call, or a
// field the sugar left as written because it is no form struct.
func formTargetOf(expr, lv string) (decodeTarget, error) {
	if isFormCall(expr) {
		return decodeTargetOf(expr, lv)
	}
	sel, err := gosrc.ParseSelector(expr)
	if err != nil || sel.Ptr || len(sel.Path) == 0 {
		return decodeTarget{}, fmt.Errorf("%s: not a field", expr)
	}
	return newDecodeTarget(sel.Path[0], strings.Join(append(sel.Path[1:], sel.Sel), ".")), nil
}

// formTargets returns the for expression of each form outside a loop.
func formTargets(nodes []parser.Node) []string {
	var exprs []string
	templsrc.Elements(nodes, false, func(e *parser.Element) {
		if expr, ok := formFor(e); ok {
			exprs = append(exprs, expr)
		}
	})
	return exprs
}

// formFor returns the expression of a form's for attribute.
func formFor(e *parser.Element) (string, bool) {
	if e.Name != "form" {
		return "", false
	}
	for _, a := range e.Attributes {
		if attr, ok := a.(*parser.ExpressionAttribute); ok && attr.Key.String() == "for" {
			return attr.Expression.Value, true
		}
	}
	return "", false
}

// checkFormIDs rejects a form with phx-change and no id, in loops too.
func checkFormIDs(t templsrc.Template) error {
	var err error
	templsrc.Elements(t.Node.Children, true, func(e *parser.Element) {
		if err == nil && e.Name == "form" && needsID(e) {
			err = errors.New("a form with phx-change has no id, so the client cannot recover its typed text after a reconnect: add an id, or phx-ignore-missing-id")
		}
	})
	return err
}

// needsID reports a phx-change without an id or an opt-out.
func needsID(e *parser.Element) bool {
	return hasAttribute(e.Attributes, "phx-change") && !hasAttribute(e.Attributes, "id") &&
		!hasAttribute(e.Attributes, "phx-ignore-missing-id") &&
		templsrc.ConstantAttribute(e, "phx-auto-recover") != "ignore"
}

// hasAttribute reports the key among the attributes, conditional ones included.
func hasAttribute(attrs []parser.Attribute, key string) bool {
	for _, a := range attrs {
		var k parser.AttributeKey
		switch a := a.(type) {
		case *parser.ConditionalAttribute:
			if hasAttribute(a.Then, key) || hasAttribute(a.Else, key) {
				return true
			}
		case *parser.ConstantAttribute:
			k = a.Key
		case *parser.BoolConstantAttribute:
			k = a.Key
		case *parser.ExpressionAttribute:
			k = a.Key
		case *parser.BoolExpressionAttribute:
			k = a.Key
		}
		if k != nil && k.String() == key {
			return true
		}
	}
	return false
}

// dispatchTable is the dispatch table of one type, with the template whose file writes it.
type dispatchTable struct {
	owner    string // the template whose file writes it
	recv     string // the receiver's name in the entries
	recvType string // the receiver's type in the method
	entries  []handlerBinding
}

func newDispatchTable(owner, recv, recvType string, entries []handlerBinding) dispatchTable {
	return dispatchTable{owner: owner, recv: recv, recvType: recvType, entries: entries}
}
