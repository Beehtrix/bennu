// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"bytes"
	"errors"
	"fmt"
	"go/format"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/gosrc"
	"github.com/bilus/live-templ/templsrc"
	"github.com/bilus/live-templ/tree"
)

// liveGenerator writes the _live.go file of a template file.
type liveGenerator struct {
	templPath string // the template, as livegen was given it
	livePath  string // the file this generator writes
	pkg       gosrc.Package
	names     *gosrc.Names    // import names shared across the run
	inliner   dispatchInliner // lists what a page's table gets for its nested components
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
	used := []gosrc.Import{gosrc.NewImport(reflect.TypeFor[tree.Tree]().PkgPath(), "")}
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
	if componentName.MatchString(body) {
		add(gosrc.NewImport(reflect.TypeFor[component.ID]().PkgPath(), ""))
	}
	return used, nil
}

// componentName matches a use of the component package's name.
var componentName = regexp.MustCompile(`\bcomponent\.`)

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
	if err := g.generateDispatchTarget(group); err != nil {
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
			if !h.receiverRecorded {
				entries = append(entries, newTableEntry(t.Name, pageTarget(), owner, h))
			}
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
	if owner == "" {
		return list, nil
	}
	recorded, err := g.recordedBindings()
	if err != nil {
		return nil, err
	}
	for _, r := range recorded[group[0].stateTypeName()] {
		if list, err = addEntry(list, newTableEntry(r.template, pageTarget(), owner, r.h)); err != nil {
			return nil, err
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
	for _, u := range g.inliner.templates.Templates() {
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
				g.recorded[h.method.Type] = append(g.recorded[h.method.Type], newRecordedBindingOf(t.Name, h))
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
	for _, u := range g.inliner.templates.Templates() {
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

// targetCases lists a state type's literal and row DispatchTarget cases from its templates.
func (g *liveGenerator) targetCases(group []liveTempl) ([]targetCase, []rowCase, error) {
	owner := ""
	if state, err := group[0].State(); err == nil {
		owner = state.Name
	}
	var list []targetCase
	var rows []rowCase
	for _, t := range group {
		calls := componentSlots(t.slots)
		if len(calls) == 0 {
			continue
		}
		state, err := t.State()
		if err != nil {
			return nil, nil, fmt.Errorf("template %s: %w", t.Name, err)
		}
		var names []string
		for _, c := range calls {
			if c.rowName != "" {
				row, err := g.rowCase(t.Name, c, state, owner)
				if err != nil {
					return nil, nil, fmt.Errorf("template %s: %w", t.Name, err)
				}
				if rows, err = addRowCase(rows, row); err != nil {
					return nil, nil, err
				}
				continue
			}
			name, err := targetName(c)
			if err != nil {
				return nil, nil, fmt.Errorf("template %s: %w", t.Name, err)
			}
			if slices.Contains(names, name) {
				return nil, nil, fmt.Errorf("template %s: @%s: two components share the id %s", t.Name, c.callee, name)
			}
			names = append(names, name)
			nested, err := renameState(c.state, state.Name, owner)
			if err != nil {
				return nil, nil, fmt.Errorf("template %s: %w", t.Name, err)
			}
			if c.key != "" {
				if name, err = renameState(name, state.Name, owner); err != nil {
					return nil, nil, fmt.Errorf("template %s: %w", t.Name, err)
				}
			}
			if list, err = addCase(list, newTargetCase(t.Name, name, c.key != "", nested)); err != nil {
				return nil, nil, err
			}
		}
	}
	if err := checkRowShapedIDs(list, rows); err != nil {
		return nil, nil, err
	}
	return list, rows, nil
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

// rowCase is one template's DispatchTarget block for a component call in a row.
type rowCase struct {
	template string
	name     string    // the row id's name: Items
	loops    []rowLoop // the loops to replay, the outermost first
	state    string    // the call's state argument, over the receiver: &it.Counter
}

func newRowCase(template, name string, loops []rowLoop, state string) rowCase {
	return rowCase{template: template, name: name, loops: loops, state: state}
}

// sameReplay reports whether two row cases replay the same loops to the same state.
func (c rowCase) sameReplay(o rowCase) bool {
	return c.state == o.state && slices.EqualFunc(c.loops, o.loops, rowLoop.equal)
}

// rowLoop is one loop of a row case, replayed as written over the receiver.
type rowLoop struct {
	lhs     string // the header before the range expression, as written: _, it := range
	rangeOf string
	keyExpr string
	nilVar  string   // the element to skip when nil, for a visible pointer type
	unread  []string // the loop's variables without a read in the replay
}

func newRowLoop(lhs, rangeOf, keyExpr, nilVar string, unread []string) rowLoop {
	return rowLoop{lhs: lhs, rangeOf: rangeOf, keyExpr: keyExpr, nilVar: nilVar, unread: unread}
}

// equal reports whether two loops replay alike.
func (l rowLoop) equal(o rowLoop) bool {
	return l.lhs == o.lhs && l.rangeOf == o.rangeOf && l.keyExpr == o.keyExpr &&
		l.nilVar == o.nilVar && slices.Equal(l.unread, o.unread)
}

// header returns the loop's header as the replay writes it.
func (l rowLoop) header() string { return l.lhs + l.rangeOf }

// rowCase builds a row call's case with owner as the receiver's name.
func (g *liveGenerator) rowCase(template string, c componentSlot, state gosrc.Param, owner string) (rowCase, error) {
	nested, err := renameState(c.state, state.Name, owner)
	if err != nil {
		return rowCase{}, err
	}
	loops := make([]rowLoop, len(c.loops))
	reads := []string{nested}
	for i := len(c.loops) - 1; i >= 0; i-- {
		l := c.loops[i]
		if owner != state.Name && slices.Contains(l.vars, owner) {
			return rowCase{}, fmt.Errorf("for %s: the loop variable %s is the name of another template's state parameter, which the shared DispatchTarget uses", l.header.text, owner)
		}
		rangeOf, err := renameState(l.rangeOf, state.Name, owner)
		if err != nil {
			return rowCase{}, err
		}
		keyExpr, err := renameState(l.keyExpr, state.Name, owner)
		if err != nil {
			return rowCase{}, err
		}
		nilVar := ""
		if typ, ok := fieldTypeOf(g.pkg, state, l.rangeOf); ok && l.value != "" && pointerElements(typ.Text) {
			nilVar = l.value
		}
		reads = append(reads, keyExpr)
		unread, err := unreadVars(l.vars, nilVar, reads)
		if err != nil {
			return rowCase{}, fmt.Errorf("for %s: %w", l.header.text, err)
		}
		loops[i] = newRowLoop(strings.TrimSuffix(l.header.text, l.rangeOf), rangeOf, keyExpr, nilVar, unread)
		reads = append(reads, rangeOf)
	}
	return newRowCase(template, c.rowName, loops, nested), nil
}

// unreadVars lists the variables without a read in the expressions or the nil check.
func unreadVars(vars []string, nilVar string, reads []string) ([]string, error) {
	var unread []string
	for _, v := range vars {
		read := v == nilVar
		for _, expr := range reads {
			if read {
				break
			}
			uses, err := gosrc.UsesIdent(expr, v)
			if err != nil {
				return nil, err
			}
			read = uses
		}
		if !read {
			unread = append(unread, v)
		}
	}
	return unread, nil
}

// addRowCase adds a row case, skips a copy, and rejects another replay.
func addRowCase(list []rowCase, c rowCase) ([]rowCase, error) {
	i := slices.IndexFunc(list, func(o rowCase) bool { return o.name == c.name })
	if i < 0 {
		return append(list, c), nil
	}
	if !list[i].sameReplay(c) {
		return nil, fmt.Errorf("template %s: the row id %s replays another loop in %s", c.template, c.name, list[i].template)
	}
	return list, nil
}

// checkRowShapedIDs rejects a literal id the walk would read as a row.
func checkRowShapedIDs(cases []targetCase, rows []rowCase) error {
	for _, c := range cases {
		for _, r := range rows {
			if !c.key && component.RowKeys(c.name, r.name) != nil {
				return fmt.Errorf("template %s: the id %s reads as a row of the loop %s, so give the call an id with WithID", c.template, c.name, r.name)
			}
		}
	}
	return nil
}
