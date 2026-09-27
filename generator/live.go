// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"bytes"
	"errors"
	"fmt"
	"go/format"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/live-templ/gosrc"
	"github.com/bilus/live-templ/templsrc"
	"github.com/bilus/live-templ/tree"
)

// liveGenerator writes the _live.go file of a template file.
type liveGenerator struct {
	templPath string // the template, as livegen was given it
	livePath  string // the file this generator writes
	pkg       gosrc.Package
	inliner   dispatchInliner // lists what a page's table gets for its nested components
	buf       bytes.Buffer
}

// newLiveGenerator returns the generator for a template and its _live.go,
// over the package scan.
func newLiveGenerator(templPath, livePath string, pkg gosrc.Package) *liveGenerator {
	return &liveGenerator{templPath: templPath, livePath: livePath, pkg: pkg}
}

// generate writes formatted text to the file.
func (g *liveGenerator) generate(format string, args ...any) {
	fmt.Fprintf(&g.buf, format, args...)
}

// run generates the file for a parsed template file that has live
// templates.
func (g *liveGenerator) run(tf *parser.TemplateFile) ([]byte, error) {
	inliner, err := newDispatchInliner(g.pkg)
	if err != nil {
		return nil, err
	}
	g.inliner = inliner
	for _, n := range tf.Nodes {
		node, ok := n.(*parser.HTMLTemplate)
		if !ok {
			continue
		}
		t, err := templsrc.ParseTemplate(node)
		if err != nil {
			return nil, err
		}
		if err := g.generateTemplateCode(t); err != nil {
			return nil, err
		}
	}
	if g.buf.Len() == 0 {
		return nil, nil
	}
	body := g.buf.String()
	paths, err := usedImports(tf, body)
	if err != nil {
		return nil, err
	}
	g.buf.Reset()
	g.generateHeader(tf.Package.Expression.Value, paths)
	g.buf.WriteString(body)
	src, err := format.Source(g.buf.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format: %w", err)
	}
	return gosrc.PlaceDirectives(src, g.livePath), nil
}

// usedImports is the template file's imports that are in use by the
// generated code.
func usedImports(tf *parser.TemplateFile, body string) ([]string, error) {
	treePkgPath := reflect.TypeOf((*tree.Tree)(nil)).Elem().PkgPath()
	paths := []string{treePkgPath}
	for _, n := range tf.Nodes {
		g, ok := n.(*parser.TemplateFileGoExpression)
		if !ok {
			continue
		}
		src := "package p\n" + g.Expression.Value
		imports, err := gosrc.ParseImports(src)
		if err != nil {
			return nil, err
		}

		for _, imp := range imports {
			if imp.Path == treePkgPath {
				continue
			}
			named := regexp.MustCompile(`\b` + regexp.QuoteMeta(imp.Name()) + `\.`)
			if named.MatchString(body) {
				paths = append(paths, imp.Path)
			}
		}
	}
	if strings.Contains(body, "form.Decode(") && !slices.Contains(paths, formPath) {
		paths = append(paths, formPath)
	}
	if templName.MatchString(body) && !slices.Contains(paths, templPath) {
		paths = append(paths, templPath)
	}
	return paths, nil
}

// templPath is the import path of templ's runtime.
const templPath = "github.com/a-h/templ"

// templName matches a use of templ's package name.
var templName = regexp.MustCompile(`\btempl\.`)

// generateTemplateCode writes a template's tree function, and its type's dispatch methods once.
func (g *liveGenerator) generateTemplateCode(t templsrc.Template) error {
	templ, err := parseLiveTemplate(t)
	if errors.Is(err, errPlainTemplate) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := g.checkChildren(templ); err != nil {
		return err
	}
	if err := g.generateTreeFunc(templ); err != nil {
		return fmt.Errorf("template %s: %w", templ.Name, err)
	}
	group := g.liveGroup(templ)
	if group[0].Name != templ.Name {
		return nil
	}
	if err := g.generateDispatchTable(group); err != nil {
		return err
	}
	return g.generateDispatchTarget(group)
}

// checkChildren rejects children for a callee without a template in the package.
func (g *liveGenerator) checkChildren(t liveTempl) error {
	for _, c := range componentSlots(t.slots) {
		if _, ok := g.inliner.templates.Lookup(c.callee); c.children && !ok {
			return fmt.Errorf("template %s: @%s: children are not supported yet for a callee without a template in the package", t.Name, c.callee)
		}
	}
	return nil
}

// renderTreeFuncName is the tree rendering function's name for a template:
// helloPage becomes helloPageTree.
func renderTreeFuncName(templateName string) string {
	return fmt.Sprintf("%sTree", templateName)
}

// marked wraps the excerpt in a directive to the template and one back.
func (g *liveGenerator) marked(e excerpt) string {
	return gosrc.Marked(e.text, g.templPath, int(e.at.Line)+1, int(e.at.Col)+1)
}

// targetName returns the id or the key naming a call's component.
func targetName(c componentSlot) (string, error) {
	if c.key != "" {
		return c.key, nil
	}
	if c.id.IsEmpty() {
		return "", fmt.Errorf("@%s: the call has no id", c.callee)
	}
	return c.id.String(), nil
}

// liveGroup parses the templates on t's state type in package order, or t alone.
func (g *liveGenerator) liveGroup(t liveTempl) []liveTempl {
	state, err := t.State()
	if err != nil {
		return []liveTempl{t}
	}
	found := g.inliner.templates.FindByStateParam(state)
	if !slices.ContainsFunc(found, func(u templsrc.Template) bool { return u.Name == t.Name }) {
		return []liveTempl{t}
	}
	var group []liveTempl
	for _, u := range found {
		if u.Name == t.Name {
			group = append(group, t)
			continue
		}
		if parsed, err := parseLiveTemplate(u); err == nil {
			group = append(group, parsed)
		}
	}
	return group
}

// tableEntry is one entry of a state type's dispatch table, from one template.
type tableEntry struct {
	template string         // the template the entry comes from: cell
	target   dispatchTarget // the state the entry calls its handler on
	recv     string         // the name of that state in the entry: c
	h        handlerBinding
}

func newTableEntry(template string, target dispatchTarget, recv string, h handlerBinding) tableEntry {
	return tableEntry{template: template, target: target, recv: recv, h: h}
}

// key returns the event name the entry answers.
func (e tableEntry) key() string { return e.h.method.At(e.target.id).String() }

// state returns the expression of the state the entry calls its handler on.
func (e tableEntry) state() string {
	if e.target.state == "" {
		return e.recv
	}
	return e.target.state
}

// sameHandler reports whether two entries call one handler on one state.
func (e tableEntry) sameHandler(o tableEntry) bool {
	return e.state() == o.state() && e.h.field == o.h.field && e.h.fill == o.h.fill
}

// tableEntries lists a state type's table entries from each template on the type.
func (g *liveGenerator) tableEntries(group []liveTempl) ([]tableEntry, error) {
	owner := ""
	if state, err := group[0].State(); err == nil {
		owner = state.Name
	}
	var list []tableEntry
	for _, t := range group {
		inlined := g.inliner.entries(t)
		if len(t.sources) == 0 && len(inlined) == 0 {
			continue
		}
		state, err := t.State()
		if err != nil {
			return nil, fmt.Errorf("template %s: %w", t.Name, err)
		}
		bindings, err := collectHandlerBindings(t, g.pkg)
		if err != nil {
			return nil, fmt.Errorf("template %s: %w", t.Name, err)
		}
		entries := make([]tableEntry, 0, len(bindings)+len(inlined))
		for _, h := range bindings {
			entries = append(entries, newTableEntry(t.Name, pageTarget(), owner, h))
		}
		for _, in := range inlined {
			target, err := in.target.renamed(state.Name, owner)
			if err != nil {
				return nil, fmt.Errorf("template %s: %w", t.Name, err)
			}
			entries = append(entries, newTableEntry(t.Name, target, in.local, in.h))
		}
		for _, e := range entries {
			if list, err = addEntry(list, e); err != nil {
				return nil, err
			}
		}
	}
	return list, nil
}

// addEntry adds an entry, skips a copy, and rejects another handler for its name.
func addEntry(list []tableEntry, e tableEntry) ([]tableEntry, error) {
	i := slices.IndexFunc(list, func(o tableEntry) bool { return o.key() == e.key() })
	if i < 0 {
		return append(list, e), nil
	}
	if !list[i].sameHandler(e) {
		return nil, fmt.Errorf("template %s: the event %s has another handler in %s", e.template, e.key(), list[i].template)
	}
	return list, nil
}

// andList joins names with commas, and with and before the last name.
func andList(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// targetCase is one case of a state type's DispatchTarget, from one template.
type targetCase struct {
	template string // the template the call is in: boardPage
	name     string // the segment the case answers, Left, or a key, "#" + b.Key
	key      bool   // the name is a key expression
	state    string // the nested state, over the receiver: &b.Left
}

func newTargetCase(template, name string, key bool, state string) targetCase {
	return targetCase{template: template, name: name, key: key, state: state}
}

// label returns the quoted name, or the key expression itself.
func (c targetCase) label() string {
	if c.key {
		return c.name
	}
	return strconv.Quote(c.name)
}

// targetCases lists a state type's DispatchTarget cases from each template on the type.
func (g *liveGenerator) targetCases(group []liveTempl) ([]targetCase, error) {
	owner := ""
	if state, err := group[0].State(); err == nil {
		owner = state.Name
	}
	var list []targetCase
	for _, t := range group {
		calls := componentSlots(t.slots)
		if len(calls) == 0 {
			continue
		}
		state, err := t.State()
		if err != nil {
			return nil, fmt.Errorf("template %s: %w", t.Name, err)
		}
		names := make([]string, len(calls))
		for i, c := range calls {
			if names[i], err = targetName(c); err != nil {
				return nil, fmt.Errorf("template %s: %w", t.Name, err)
			}
			if slices.Contains(names[:i], names[i]) {
				return nil, fmt.Errorf("template %s: @%s: two components share the id %s", t.Name, c.callee, names[i])
			}
		}
		for i, c := range calls {
			nested, err := renameState(c.state, state.Name, owner)
			if err != nil {
				return nil, fmt.Errorf("template %s: %w", t.Name, err)
			}
			name := names[i]
			if c.key != "" {
				if name, err = renameState(name, state.Name, owner); err != nil {
					return nil, fmt.Errorf("template %s: %w", t.Name, err)
				}
			}
			if list, err = addCase(list, newTargetCase(t.Name, name, c.key != "", nested)); err != nil {
				return nil, err
			}
		}
	}
	return list, nil
}

// addCase adds a case, skips a copy, and rejects another state for its name.
func addCase(list []targetCase, c targetCase) ([]targetCase, error) {
	i := slices.IndexFunc(list, func(o targetCase) bool { return o.name == c.name })
	if i < 0 {
		return append(list, c), nil
	}
	if list[i].state != c.state {
		return nil, fmt.Errorf("template %s: the id %s names another state in %s", c.template, c.name, list[i].template)
	}
	return list, nil
}
