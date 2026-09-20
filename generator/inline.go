// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/live-templ/gosrc"
)

// instance is a nested instance as the page's dispatch entry reaches it.
type instance struct {
	ids   string // the ids on the way, joined as in an event name: Left/Inner
	param string // the state parameter of the instance's template: c
	state string // the state, as an expression over the page's state: &(&b.Left).Inner
	ctx   string // the ctx, as an expression over lv: lv.WithID("Left").WithID("Inner")
}

func newInstance(ids, param, state, ctx string) instance {
	return instance{ids: ids, param: param, state: state, ctx: ctx}
}

// pageInstance returns the page itself, whose state is the table's receiver.
func pageInstance(t liveTempl) instance {
	param := ""
	// A page without a state parameter has no state for an argument to name.
	if p, err := t.stateParam(); err == nil {
		param = p.Name
	}
	return newInstance("", param, "", "lv")
}

// nested returns the instance that a component call reaches from this one.
func (inst instance) nested(c componentSlot, param string) (instance, error) {
	state := c.state
	if inst.state != "" {
		replaced, err := gosrc.ReplaceIdent(c.state, inst.param, "("+inst.state+")")
		if err != nil {
			return instance{}, err
		}
		state = replaced
	}
	ids, ctx := inst.ids, inst.ctx
	if c.id != "" {
		ids = joinSegments(inst.ids, c.id)
		ctx = fmt.Sprintf("%s.WithID(%q)", inst.ctx, c.id)
	}
	return newInstance(ids, param, state, ctx), nil
}

// inlinedEntry is a nested instance's handler, in the page's table under
// the prefixed event name.
type inlinedEntry struct {
	name string
	inst instance
	h    handlerBinding
}

func newInlinedEntry(name string, inst instance, h handlerBinding) inlinedEntry {
	return inlinedEntry{name: name, inst: inst, h: h}
}

// dispatchInliner lists what a page's table gets for its nested instances,
// from the package's templates and types.
type dispatchInliner struct {
	templates map[string]liveTempl // the package's live templates, by name
	pkg       gosrc.Package
}

// newDispatchInliner reads the package's templates from its path.
func newDispatchInliner(pkg gosrc.Package) dispatchInliner {
	return dispatchInliner{templates: packageTemplates(pkg.Path), pkg: pkg}
}

// entries lists the entries for the handlers of every nested instance a
// template reaches.
func (in dispatchInliner) entries(t liveTempl) []inlinedEntry {
	var list []inlinedEntry
	var expand func(t liveTempl, from instance, chain []string)
	expand = func(t liveTempl, from instance, chain []string) {
		for _, c := range componentSlots(t.slots) {
			callee, ok := in.templates[c.callee]
			if !ok || slices.Contains(chain, c.callee) {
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
			inst, err := from.nested(c, state.Name)
			if err != nil {
				continue
			}
			for _, h := range bindings {
				list = append(list, newInlinedEntry(joinSegments(inst.ids, h.event()), inst, h))
			}
			expand(callee, inst, append(slices.Clone(chain), c.callee))
		}
	}
	expand(t, pageInstance(t), []string{t.name})
	return list
}

// joinSegments joins an event name's segments with a slash.
func joinSegments(ids, segment string) string {
	if ids == "" {
		return segment
	}
	return ids + "/" + segment
}

// packageTemplates is the package's live templates, by name.
func packageTemplates(dir string) map[string]liveTempl {
	templates := map[string]liveTempl{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return templates
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".templ") {
			continue
		}
		tf, err := parseTemplate(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		for _, n := range tf.Nodes {
			t, ok := n.(*parser.HTMLTemplate)
			if !ok {
				continue
			}
			if lt, err := parseLiveTemplate(t); err == nil {
				templates[lt.name] = lt
			}
		}
	}
	return templates
}
