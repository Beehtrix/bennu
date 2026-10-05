// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"bytes"
	"errors"
	"fmt"
	"go/format"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

// liveGenerator writes the _live.go file of a template file.
type liveGenerator struct {
	templPath string // the template, as the bennu CLI was given it
	livePath  string // the file this generator writes
	pkg       gosrc.Package
	names     *gosrc.Names     // import names shared across the run
	templates templsrc.Package // the package's live templates, as the transforms leave them
	buf       bytes.Buffer
	err       error                        // the first error of an emitter
	statics   staticsTable                 // statics slices for the current tree function
	recorded  map[string][]recordedBinding // cached recorded handlers grouped by receiver type
}

// newLiveGenerator creates a generator for a template's _live.go file.
// It uses the parsed package and the run's shared import names.
func newLiveGenerator(templPath, livePath string, pkg gosrc.Package, names *gosrc.Names) *liveGenerator {
	return &liveGenerator{templPath: templPath, livePath: livePath, pkg: pkg, names: names}
}

// staticsTable collects one tree function's statics slices in emission order.
// Generated trees share these slices through a package variable.
type staticsTable struct {
	fn    string     // the tree function
	lists [][]string // the statics, by index
}

func newStaticsTable(fn string) staticsTable { return staticsTable{fn: fn} }

// name appends Statics to the tree function's name.
func (s staticsTable) name() string { return s.fn + "Statics" }

// ref appends a statics slice and returns its package-variable index expression.
func (s *staticsTable) ref(statics []string) string {
	s.lists = append(s.lists, statics)
	return s.name() + "[" + strconv.Itoa(len(s.lists)-1) + "]"
}

// generate writes formatted text to the file.
func (g *liveGenerator) generate(format string, args ...any) {
	fmt.Fprintf(&g.buf, format, args...)
}

// run generates the file for a parsed template file that has live
// templates.
func (g *liveGenerator) run(tf *parser.TemplateFile) ([]byte, error) {
	templates, err := packageTemplates(g.pkg)
	if err != nil {
		return nil, err
	}
	g.templates = templates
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
	if g.err != nil {
		return nil, g.err
	}
	if g.buf.Len() == 0 {
		return nil, nil
	}
	body := g.buf.String()
	imports, err := usedImports(g.names, filepath.Dir(g.templPath), tf, body)
	if err != nil {
		return nil, err
	}
	g.buf.Reset()
	g.generateHeader(tf.Package.Expression.Value, imports)
	g.buf.WriteString(body)
	src, err := format.Source(g.buf.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format: %w", err)
	}
	return gosrc.PlaceDirectives(src, g.livePath), nil
}

// usedImports returns imports with their aliases, using names loaded for dir.
// It keeps imports used by body and adds runtime imports by path and name.
func usedImports(names *gosrc.Names, dir string, tf *parser.TemplateFile, body string) ([]gosrc.Import, error) {
	var imports []gosrc.Import
	for _, n := range tf.Nodes {
		g, ok := n.(*parser.TemplateFileGoExpression)
		if !ok {
			continue
		}
		found, err := gosrc.ParseImports("package p\n" + g.Expression.Value)
		if err != nil {
			return nil, err
		}
		imports = append(imports, found...)
	}
	if err := names.Load(dir, imports); err != nil {
		return nil, err
	}
	var used []gosrc.Import
	add := func(imp gosrc.Import) {
		if !slices.ContainsFunc(used, func(u gosrc.Import) bool {
			return u.Path == imp.Path && names.Name(dir, u) == names.Name(dir, imp)
		}) {
			used = append(used, imp)
		}
	}
	for _, imp := range imports {
		named := regexp.MustCompile(`\b` + regexp.QuoteMeta(names.Name(dir, imp)) + `\.`)
		if named.MatchString(body) {
			add(imp)
		}
	}
	if strings.Contains(body, "form.Decode(") {
		add(gosrc.NewImport(formPath, ""))
	}
	if templName.MatchString(body) {
		add(gosrc.NewImport(templPath, ""))
	}
	if livegenName.MatchString(body) {
		add(gosrc.NewImport(templsrc.LivegenPkgPath, ""))
	}
	return used, nil
}

// livegenName matches a use of the livegen package's name.
var livegenName = regexp.MustCompile(`\b` + regexp.QuoteMeta(templsrc.LivegenPkgName) + `\.`)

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
	if err := g.checkComponentIDs(group); err != nil {
		return err
	}
	tables, err := g.receiverTables(templ)
	if err != nil {
		return err
	}
	for _, name := range tables {
		g.generateReceiverTable(name, g.recorded[name])
	}
	return nil
}

// checkChildren rejects children for a callee without a template in the package.
func (g *liveGenerator) checkChildren(t liveTempl) error {
	for _, c := range componentSlots(t.slots) {
		if _, ok := g.templates.Lookup(c.callee); c.children && !ok {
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
//
//	/*@at board.templ:8:24@*/c.Count/*@back@*/
//	^^^^^^^^^^^^^^^^^^^^^^^^^       ^^^^^^^^^^
//	to e.at, 1-based         e.text back to this file
//	/*line board.templ:8:24*/c.Count/*line board_live.go:17:85*/
//	the same text once PlaceDirectives has run on the formatted file
func (g *liveGenerator) marked(e excerpt) string {
	line, col := int(e.at.Line)+1, int(e.at.Col)+1
	text, err := gosrc.Marked(e.text, g.templPath, line, col)
	if err != nil {
		if g.err == nil {
			g.err = fmt.Errorf("%d:%d: %w", line, col, err)
		}
		return e.text
	}
	return text
}

// liveGroup parses the templates on t's state type in package order, or t alone.
func (g *liveGenerator) liveGroup(t liveTempl) []liveTempl {
	state, err := t.State()
	if err != nil {
		return []liveTempl{t}
	}
	found := g.templates.FindByStateParam(state)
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
	template string // the template the entry comes from: cell
	recv     string // the name of the state in the entry: c
	h        handlerBinding
}

func newTableEntry(template, recv string, h handlerBinding) tableEntry {
	return tableEntry{template: template, recv: recv, h: h}
}

// key returns the event name the entry answers.
func (e tableEntry) key() string { return e.h.key }

// sameHandler reports whether two entries call one handler on one state.
func (e tableEntry) sameHandler(o tableEntry) bool {
	return e.recv == o.recv && e.h.field == o.h.field && e.h.fill == o.h.fill
}

// tableEntries lists a state type's table entries from each template on the type.
func (g *liveGenerator) tableEntries(group []liveTempl) ([]tableEntry, error) {
	owner := ""
	if state, err := group[0].State(); err == nil {
		owner = state.Name
	}
	var list []tableEntry
	for _, t := range group {
		if len(t.sources) == 0 {
			continue
		}
		bindings, err := collectHandlerBindings(t, g.pkg)
		if err != nil {
			return nil, fmt.Errorf("template %s: %w", t.Name, err)
		}
		for _, h := range bindings {
			if h.receiverRecorded {
				continue
			}
			if list, err = addEntry(list, newTableEntry(t.Name, owner, h)); err != nil {
				return nil, err
			}
		}
	}
	if owner == "" {
		return list, nil
	}
	recorded, err := g.recordedBindings()
	if err != nil {
		return nil, err
	}
	for _, r := range recorded[group[0].stateTypeName()] {
		if list, err = addEntry(list, newTableEntry(r.template, owner, r.h)); err != nil {
			return nil, err
		}
	}
	return list, nil
}

// checkComponentIDs rejects a repeated id in a template, or one id over two states.
func (g *liveGenerator) checkComponentIDs(group []liveTempl) error {
	owner := ""
	if state, err := group[0].State(); err == nil {
		owner = state.Name
	}
	states := map[string]string{}    // each id's state, over the owner
	templates := map[string]string{} // the template that gave the id its state
	for _, t := range group {
		state, err := t.State()
		if err != nil {
			continue
		}
		var names []string
		for _, c := range componentSlots(t.slots) {
			if c.rowName != "" {
				continue
			}
			name := c.key
			if name == "" {
				name = c.id.String()
			}
			if slices.Contains(names, name) {
				return fmt.Errorf("template %s: @%s: two components share the id %s", t.Name, c.callee, name)
			}
			names = append(names, name)
			nested, err := renameState(c.state, state.Name, owner)
			if err != nil {
				return fmt.Errorf("template %s: %w", t.Name, err)
			}
			if prev, ok := states[name]; ok && prev != nested {
				return fmt.Errorf("template %s: the id %s names another state in %s", t.Name, name, templates[name])
			}
			states[name], templates[name] = nested, t.Name
		}
	}
	return nil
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

// recordedBinding pairs a handler on a recorded receiver with its source template.
type recordedBinding struct {
	template string
	h        handlerBinding
}

// newRecordedBindingOf pairs a recorded handler binding with its source template.
func newRecordedBindingOf(template string, h handlerBinding) recordedBinding {
	return recordedBinding{template: template, h: h}
}

// recordedBindings collects and caches the package's recorded handlers by receiver type.
func (g *liveGenerator) recordedBindings() (map[string][]recordedBinding, error) {
	if g.recorded != nil {
		return g.recorded, nil
	}
	g.recorded = map[string][]recordedBinding{}
	for _, u := range g.templates.Templates() {
		t, err := parseLiveTemplate(u)
		if err != nil {
			continue
		}
		bindings, err := collectHandlerBindings(t, g.pkg)
		if err != nil {
			return nil, fmt.Errorf("template %s: %w", t.Name, err)
		}
		for _, h := range bindings {
			if h.receiverRecorded {
				g.recorded[h.typ] = append(g.recorded[h.typ], newRecordedBindingOf(t.Name, h))
			}
		}
	}
	return g.recorded, nil
}

// receiverTables lists receiver types without templates whose tables this template must write.
func (g *liveGenerator) receiverTables(t liveTempl) ([]string, error) {
	recorded, err := g.recordedBindings()
	if err != nil {
		return nil, err
	}
	var names []string
	for name, list := range recorded {
		if list[0].template != t.Name || g.hasTemplates(name) {
			continue
		}
		names = append(names, name)
	}
	slices.Sort(names)
	return names, nil
}

// hasTemplates reports whether the package has a template with the given state type.
func (g *liveGenerator) hasTemplates(typeName string) bool {
	for _, u := range g.templates.Templates() {
		if s, err := u.State(); err == nil && s.Type.Name == typeName {
			return true
		}
	}
	return false
}

// andList joins names with commas, and with and before the last name.
func andList(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}
