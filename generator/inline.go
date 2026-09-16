// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/live-templ/gosrc"
)

// navStep is a step from a state to a nested instance's state.
type navStep struct {
	param string
	state string
	id    string
}

func newNavStep(param, state, id string) navStep {
	return navStep{param: param, state: state, id: id}
}

// inlinedEntry is a nested instance's handler, in the page's table under
// the prefixed event name.
type inlinedEntry struct {
	name  string
	steps []navStep
	h     handlerBinding
}

func newInlinedEntry(name string, steps []navStep, h handlerBinding) inlinedEntry {
	return inlinedEntry{name: name, steps: steps, h: h}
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
	var expand func(t liveTempl, ids string, steps []navStep, chain []string)
	expand = func(t liveTempl, ids string, steps []navStep, chain []string) {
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
			inner := ids
			if c.id != "" {
				inner = joinSegments(ids, c.id)
			}
			// The entries keep next, and a sibling's append must not overwrite it.
			next := append(slices.Clone(steps), newNavStep(state.Name, c.state, c.id))
			for _, h := range bindings {
				list = append(list, newInlinedEntry(joinSegments(inner, h.event()), next, h))
			}
			expand(callee, inner, next, append(slices.Clone(chain), c.callee))
		}
	}
	expand(t, "", nil, []string{t.name})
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
