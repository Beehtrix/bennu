// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
	"github.com/bilus/bennu/internal/transform"
)

// livePackage is a directory's Go package and its templ files, as the transforms leave them,
// with each live template parsed and each dispatch table worked out once.
type livePackage struct {
	pkg            gosrc.Package
	templates      templsrc.Package
	live           map[string]liveTempl // the parsed live templates, by name
	stateTables    []dispatchTable      // the tables of the state types, in package order
	receiverTables []dispatchTable      // the tables of recorded types without templates, by type name
}

func newLivePackage(pkg gosrc.Package, templates templsrc.Package, live map[string]liveTempl, stateTables, receiverTables []dispatchTable) livePackage {
	return livePackage{pkg: pkg, templates: templates, live: live, stateTables: stateTables, receiverTables: receiverTables}
}

// loadLivePackage scans dir's Go package, loads its templ files with the transforms applied,
// and analyses the live templates.
func loadLivePackage(dir string, names *gosrc.Names) (livePackage, error) {
	pkg, err := gosrc.Parse(dir, names)
	if err != nil {
		return livePackage{}, fmt.Errorf("%s: %w", dir, err)
	}
	templates, err := templsrc.Load(dir, func(tf *parser.TemplateFile) error { return transform.ApplyAll(tf, pkg) })
	if err != nil {
		return livePackage{}, err
	}
	return analyse(dir, pkg, templates)
}

// analyse parses each live template, collects its handlers, and works out the package's tables.
func analyse(dir string, pkg gosrc.Package, templates templsrc.Package) (livePackage, error) {
	live := map[string]liveTempl{}
	bindings := map[string][]handlerBinding{}
	for _, f := range templates.Files() {
		for _, t := range f.Templates {
			parsed, err := parseLiveTemplate(t)
			if err != nil {
				return livePackage{}, fmt.Errorf("%s: %w", f.Path, err)
			}
			if bindings[t.Name], err = collectHandlerBindings(parsed, pkg); err != nil {
				return livePackage{}, fmt.Errorf("%s: template %s: %w", f.Path, t.Name, err)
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
	return newLivePackage(pkg, templates, live, states, receiverTables(groups, recorded)), nil
}

// dispatchTable is the dispatch table of one type, with the template whose file writes it.
type dispatchTable struct {
	owner    string // the template whose _live.go file holds the table
	typeName string // the type with the DispatchTable method
	recv     string // the receiver's name in the entries
	recvType string // the receiver's type, as the method declares it
	entries  []handlerBinding
}

func newDispatchTable(owner, typeName, recv, recvType string, entries []handlerBinding) dispatchTable {
	return dispatchTable{owner: owner, typeName: typeName, recv: recv, recvType: recvType, entries: entries}
}
