// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"bytes"
	"fmt"
	"go/format"
	"maps"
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
	templPath string       // the template, as the bennu CLI was given it
	livePath  string       // the file this generator writes
	lp        livePackage  // the template's package, loaded and analysed
	names     *gosrc.Names // import names shared across the run
	buf       bytes.Buffer
	err       error        // the first error of an emitter
	statics   staticsTable // statics slices for the current tree function
}

// newLiveGenerator creates a generator for a template's _live.go file.
// It uses the loaded package and the run's shared import names.
func newLiveGenerator(templPath, livePath string, lp livePackage, names *gosrc.Names) *liveGenerator {
	return &liveGenerator{templPath: templPath, livePath: livePath, lp: lp, names: names}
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

// run generates the _live.go source of a template file, or nothing without a live template.
func (g *liveGenerator) run(f templsrc.File) ([]byte, error) {
	for _, t := range f.Templates {
		parsed, ok := g.lp.live[t.Name]
		if !ok {
			return nil, fmt.Errorf("template %s: internal error: the loaded package lacks it", t.Name)
		}
		if err := g.generateTemplateCode(parsed); err != nil {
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
	imports, err := usedImports(g.names, filepath.Dir(g.templPath), f.Tree, body)
	if err != nil {
		return nil, err
	}
	g.buf.Reset()
	g.generateHeader(f.Tree.Package.Expression.Value, imports)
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
	imports, err := templsrc.Imports(tf)
	if err != nil {
		return nil, err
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
	if templsrc.NamesLivegen(body) {
		add(gosrc.NewImport(templsrc.LivegenPkgPath, ""))
	}
	return used, nil
}

// templPath is the import path of templ's runtime.
const templPath = "github.com/a-h/templ"

// templName matches a use of templ's package name.
var templName = regexp.MustCompile(`\btempl\.`)

// generateTemplateCode writes a template's tree function, and the dispatch tables it owns.
func (g *liveGenerator) generateTemplateCode(t liveTempl) error {
	if err := g.checkChildren(t); err != nil {
		return err
	}
	if err := g.generateTreeFunc(t); err != nil {
		return fmt.Errorf("template %s: %w", t.Name, err)
	}
	for _, tbl := range g.lp.stateTables {
		if tbl.owner == t.Name {
			g.generateDispatchTable(tbl)
		}
	}
	for _, tbl := range g.lp.receiverTables {
		if tbl.owner == t.Name {
			g.generateReceiverTable(tbl)
		}
	}
	return nil
}

// checkChildren rejects children for a callee without a template in the package.
func (g *liveGenerator) checkChildren(t liveTempl) error {
	for _, c := range componentSlots(t.slots) {
		if _, ok := g.lp.templates.Lookup(c.callee); c.children && !ok {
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

// stateTables works out the table of each state type with entries, from the templates on the type.
func stateTables(groups [][]liveTempl, bindings, recorded map[string][]handlerBinding) ([]dispatchTable, error) {
	var tables []dispatchTable
	for _, group := range groups {
		var entries []handlerBinding
		var err error
		for _, t := range group {
			for _, h := range bindings[t.Name] {
				if h.receiverRecorded {
					continue
				}
				if entries, err = addEntry(entries, h); err != nil {
					return nil, err
				}
			}
		}
		state, err := group[0].State()
		if err != nil {
			return nil, fmt.Errorf("template %s: internal error: %w", group[0].Name, err)
		}
		for _, h := range recorded[state.Type.Name] {
			if entries, err = addEntry(entries, h); err != nil {
				return nil, err
			}
		}
		if err := checkComponentIDs(group); err != nil {
			return nil, err
		}
		if len(entries) > 0 {
			tables = append(tables, newDispatchTable(group[0].Name, state.Type.Name, state.Name, state.Type.Text, entries))
		}
	}
	return tables, nil
}

// checkComponentIDs rejects a repeated id in a template, or one id over two states.
func checkComponentIDs(group []liveTempl) error {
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
func addEntry(list []handlerBinding, h handlerBinding) ([]handlerBinding, error) {
	i := slices.IndexFunc(list, func(o handlerBinding) bool { return o.key == h.key })
	if i < 0 {
		return append(list, h), nil
	}
	if o := list[i]; o.field != h.field || o.fill != h.fill {
		return nil, fmt.Errorf("template %s: the event %s has another handler in %s", h.template, h.key, o.template)
	}
	return list, nil
}

// recordedBindings groups the package's recorded bindings by receiver type, one entry per event name.
func recordedBindings(list []templsrc.Template, bindings map[string][]handlerBinding) (map[string][]handlerBinding, error) {
	recorded := map[string][]handlerBinding{}
	for _, t := range list {
		for _, h := range bindings[t.Name] {
			if !h.receiverRecorded {
				continue
			}
			var err error
			if recorded[h.typ], err = addEntry(recorded[h.typ], h); err != nil {
				return nil, err
			}
		}
	}
	return recorded, nil
}

// receiverTables works out the tables of recorded types without templates, sorted by type name.
func receiverTables(groups [][]liveTempl, recorded map[string][]handlerBinding) []dispatchTable {
	var tables []dispatchTable
	for _, name := range slices.Sorted(maps.Keys(recorded)) {
		if slices.ContainsFunc(groups, func(g []liveTempl) bool { return g[0].StateTypeName() == name }) {
			continue // the state type's own table holds them
		}
		list := recorded[name]
		tables = append(tables, newDispatchTable(list[0].template, name, strings.ToLower(name[:1]), "*"+name, list))
	}
	return tables
}

// andList joins names with commas, and with and before the last name.
func andList(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}
