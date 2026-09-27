// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"slices"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/gosrc"
	"github.com/bilus/live-templ/templsrc"
)

// dispatchTarget is the state that a dispatch entry calls its handler on.
type dispatchTarget struct {
	id    component.ID // the component id, empty for the page: Left/Inner
	state string       // the state, as an expression over the page's state: &(&b.Left).Inner
}

func newDispatchTarget(id component.ID, state string) dispatchTarget {
	return dispatchTarget{id: id, state: state}
}

// pageTarget returns the page itself, whose state is the table's receiver.
func pageTarget() dispatchTarget {
	return newDispatchTarget(component.NoID(), "")
}

// nested returns the target of a component call, where param names the outer state.
func (d dispatchTarget) nested(c componentSlot, param string) (dispatchTarget, error) {
	state := c.state
	if d.state != "" {
		replaced, err := gosrc.ReplaceIdent(c.state, param, "("+d.state+")")
		if err != nil {
			return dispatchTarget{}, err
		}
		state = replaced
	}
	return newDispatchTarget(d.id.Plus(c.id), state), nil
}

// inlinedEntry is a nested component's handler, in the page's table under
// the prefixed event name.
type inlinedEntry struct {
	target dispatchTarget
	local  string // the entry's local for the target's state: c
	h      handlerBinding
}

func newInlinedEntry(target dispatchTarget, local string, h handlerBinding) inlinedEntry {
	return inlinedEntry{target: target, local: local, h: h}
}

// dispatchInliner lists what a page's table gets for its nested components,
// from the package's templates and types.
type dispatchInliner struct {
	templates templsrc.Package // the package's live templates
	pkg       gosrc.Package
}

// newDispatchInliner loads the package's templates from its path.
func newDispatchInliner(pkg gosrc.Package) (dispatchInliner, error) {
	templates, err := packageTemplates(pkg)
	if err != nil {
		return dispatchInliner{}, err
	}
	return dispatchInliner{templates: templates, pkg: pkg}, nil
}

// entries lists the entries for the handlers of every nested component a
// template reaches.
func (in dispatchInliner) entries(t liveTempl) []inlinedEntry {
	var list []inlinedEntry
	var expand func(t liveTempl, from dispatchTarget, chain []string)
	expand = func(t liveTempl, from dispatchTarget, chain []string) {
		param := ""
		// A page without a state parameter has no state for an argument to name.
		if p, err := t.State(); err == nil {
			param = p.Name
		}
		for _, c := range componentSlots(t.slots) {
			found, ok := in.templates.Lookup(c.callee)
			if !ok || c.key != "" || c.rowName != "" || slices.Contains(chain, c.callee) {
				continue
			}
			state, err := found.State()
			if err != nil {
				continue
			}
			callee, err := parseLiveTemplate(found)
			if err != nil {
				continue
			}
			bindings, err := collectHandlerBindings(callee, in.pkg)
			if err != nil {
				continue
			}
			target, err := from.nested(c, param)
			if err != nil {
				continue
			}
			for _, h := range bindings {
				list = append(list, newInlinedEntry(target, state.Name, h))
			}
			expand(callee, target, append(slices.Clone(chain), c.callee))
		}
	}
	expand(t, pageTarget(), []string{t.Name})
	return list
}

// packageTemplates loads the package's live templates, as the transforms leave them.
func packageTemplates(pkg gosrc.Package) (templsrc.Package, error) {
	parse := func(path string) (*parser.TemplateFile, error) { return parseTemplate(path, pkg) }
	return templsrc.Load(pkg.Path, parse)
}

// renamed returns the target with the name from replaced by to in its state.
func (d dispatchTarget) renamed(from, to string) (dispatchTarget, error) {
	state, err := renameState(d.state, from, to)
	if err != nil {
		return dispatchTarget{}, err
	}
	return newDispatchTarget(d.id, state), nil
}

// renameState replaces the name from with to in a state expression.
func renameState(expr, from, to string) (string, error) {
	if expr == "" || from == to {
		return expr, nil
	}
	return gosrc.ReplaceIdent(expr, from, to)
}
