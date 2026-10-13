// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package templsrc reads the templates of templ files, their signatures and their positions.
package templsrc

import (
	"errors"
	"fmt"
	"path"
	"reflect"
	"regexp"
	"runtime"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/a-h/templ/parser/v2/visitor"
	"github.com/bilus/bennu"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/livegen"
)

// Template is a template of a file, with its signature read.
type Template struct {
	Name   string
	Params []gosrc.Param
	Node   *parser.HTMLTemplate
	bennu  string // the file's name for the bennu package, or empty
}

func newTemplate(name string, params []gosrc.Param, node *parser.HTMLTemplate, bennu string) Template {
	return Template{Name: name, Params: params, Node: node, bennu: bennu}
}

// ParseTemplate reads a template's name and parameters from its node, with
// the imports of its file.
func ParseTemplate(n *parser.HTMLTemplate, imports []gosrc.Import) (Template, error) {
	name, list, ok := strings.Cut(n.Expression.Value, "(")
	if !ok {
		return Template{}, fmt.Errorf("template %q: no parameter list", n.Expression.Value)
	}
	name = strings.TrimSpace(name)
	params, err := gosrc.ParseParams(strings.TrimSuffix(strings.TrimSpace(list), ")"))
	if err != nil {
		return Template{}, fmt.Errorf("template %s: %w", name, err)
	}
	bennu := bennuName(imports)
	for i, p := range params {
		if p.Type.Pkg != "" && p.Type.Pkg == bennu {
			params[i].Type.Path = BennuPkgPath
		}
	}
	return newTemplate(name, params, n, bennu), nil
}

// bennuName returns the name the imports give bennu's import path, or empty.
func bennuName(imports []gosrc.Import) string {
	for _, imp := range imports {
		if imp.Path == BennuPkgPath && imp.Alias != "" {
			return imp.Alias
		}
		if imp.Path == BennuPkgPath {
			return BennuPkgName
		}
	}
	return ""
}

// BennuName returns the name the template's file gives the bennu package.
func (t Template) BennuName() string { return t.bennu }

// BennuPkgPath is the bennu package's import path.
var BennuPkgPath = reflect.TypeOf(bennu.App{}).PkgPath()

// BennuPkgName is the bennu package's name, as a template without an alias writes it.
var BennuPkgName = path.Base(BennuPkgPath)

// LivegenPkgPath is the import path of the package the generated code calls.
var LivegenPkgPath = pkgPathOf(runtime.FuncForPC(reflect.ValueOf(livegen.ClassAttr).Pointer()).Name())

// pkgPathOf cuts a function's package path out of its runtime name.
func pkgPathOf(funcName string) string { return funcName[:strings.LastIndex(funcName, ".")] }

// LivegenPkgName is that package's name, as the generated code writes it.
var LivegenPkgName = path.Base(LivegenPkgPath)

// livegenName matches a use of the livegen package's name.
var livegenName = regexp.MustCompile(`\b` + regexp.QuoteMeta(LivegenPkgName) + `\.`)

// NamesLivegen reports whether Go or templ text names the livegen package.
func NamesLivegen(text string) bool { return livegenName.MatchString(text) }

var ctxTypeName = reflect.TypeOf(bennu.Ctx{}).Name()

// IsCtx reports whether a parameter has the type bennu.Ctx, by value, matched by import path.
func IsCtx(p gosrc.Param) bool {
	return p.Type.Path == BennuPkgPath && p.Type.Name == ctxTypeName && !p.Type.Pointer
}

// LeadsWithCtx reports whether a parameter list starts with bennu.Ctx.
func LeadsWithCtx(params []gosrc.Param) bool {
	return len(params) > 0 && IsCtx(params[0])
}

// Lv returns the lv parameter's name, when the template's first parameter is bennu.Ctx.
func (t Template) Lv() (string, bool) {
	if !LeadsWithCtx(t.Params) {
		return "", false
	}
	return t.Params[0].Name, true
}

// State returns the state parameter, the one after lv.
func (t Template) State() (gosrc.Param, error) {
	if !LeadsWithCtx(t.Params) {
		return gosrc.Param{}, errors.New("a plain template has no state parameter")
	}
	if len(t.Params) < 2 {
		return gosrc.Param{}, errors.New("handlers and component calls need a state parameter after lv")
	}
	state := t.Params[1]
	if !state.Type.Pointer || state.Type.Pkg != "" || state.Type.Name == "" {
		return gosrc.Param{}, errors.New("the state parameter must be a pointer to a type of this package")
	}
	return state, nil
}

// StateName returns the name of the parameter after lv, or nothing without one.
func (t Template) StateName() string {
	if len(t.Params) < 2 {
		return ""
	}
	return t.Params[1].Name
}

// OutsideNames returns the names of lv and of the parameters after the state.
//
//	templ p(lv bennu.Ctx, b *B, extra *C)
//	        ^^                 ^^^^^  outside: lv, extra
//	                     ^            the state, left out
func (t Template) OutsideNames() []string {
	var names []string
	for i, p := range t.Params {
		if i != 1 {
			names = append(names, p.Name)
		}
	}
	return names
}

// StateTypeName returns the state type's name, or nothing without a state parameter.
func (t Template) StateTypeName() string {
	state, err := t.State()
	if err != nil {
		return ""
	}
	return state.Type.Name
}

// Elements calls fn on every element within the nodes, loop bodies included if loops.
func Elements(nodes []parser.Node, loops bool, fn func(*parser.Element)) {
	v := visitor.New()
	walkElement := v.Element
	v.Element = func(e *parser.Element) error {
		fn(e)
		return walkElement(e)
	}
	if !loops {
		v.ForExpression = func(*parser.ForExpression) error { return nil }
	}
	for _, n := range nodes {
		_ = n.Visit(v) // the visitor's functions return no error
	}
}

// ConstantAttribute returns the element's constant attribute value, or empty without one.
func ConstantAttribute(e *parser.Element, key string) string {
	for _, a := range e.Attributes {
		if c, ok := a.(*parser.ConstantAttribute); ok && c.Key.String() == key {
			return c.Value
		}
	}
	return ""
}
