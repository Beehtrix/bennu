// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/gosrc"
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
	templates templateSet // the package's live templates
	pkg       gosrc.Package
}

// newDispatchInliner reads the package's templates from its path.
func newDispatchInliner(pkg gosrc.Package) dispatchInliner {
	return dispatchInliner{templates: packageTemplates(pkg), pkg: pkg}
}

// entries lists the entries for the handlers of every nested component a
// template reaches.
func (in dispatchInliner) entries(t liveTempl) []inlinedEntry {
	var list []inlinedEntry
	var expand func(t liveTempl, from dispatchTarget, chain []string)
	expand = func(t liveTempl, from dispatchTarget, chain []string) {
		param := ""
		// A page without a state parameter has no state for an argument to name.
		if p, err := t.stateParam(); err == nil {
			param = p.Name
		}
		for _, c := range componentSlots(t.slots) {
			callee, ok := in.templates.lookup(c.callee)
			if !ok || c.key != "" || slices.Contains(chain, c.callee) {
				continue
			}
			state, err := callee.stateParam()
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
	expand(t, pageTarget(), []string{t.name})
	return list
}

// packageTemplates returns the package's live templates, by file name and position.
func packageTemplates(pkg gosrc.Package) templateSet {
	var list []liveTempl
	entries, err := os.ReadDir(pkg.Path)
	if err != nil {
		return newTemplateSet(nil)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".templ") {
			continue
		}
		tf, err := parseTemplate(filepath.Join(pkg.Path, entry.Name()), pkg)
		if err != nil {
			continue
		}
		for _, n := range tf.Nodes {
			t, ok := n.(*parser.HTMLTemplate)
			if !ok {
				continue
			}
			if lt, err := parseLiveTemplate(t); err == nil {
				list = append(list, lt)
			}
		}
	}
	return newTemplateSet(list)
}

// templateSet holds the package's live templates, by file name and position.
type templateSet struct {
	list []liveTempl
}

func newTemplateSet(list []liveTempl) templateSet {
	return templateSet{list: list}
}

// lookup returns the template with the name.
func (s templateSet) lookup(name string) (liveTempl, bool) {
	i := slices.IndexFunc(s.list, func(t liveTempl) bool { return t.name == name })
	if i < 0 {
		return liveTempl{}, false
	}
	return s.list[i], true
}

// sharingState returns the set's templates on t's state type in order, or t alone.
func (s templateSet) sharingState(t liveTempl) []liveTempl {
	state, err := t.stateParam()
	if err != nil {
		return []liveTempl{t}
	}
	var group []liveTempl
	for _, u := range s.list {
		if p, err := u.stateParam(); err == nil && p.Type.Name == state.Type.Name {
			group = append(group, u)
		}
	}
	if _, ok := newTemplateSet(group).lookup(t.name); !ok {
		return []liveTempl{t}
	}
	return group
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
