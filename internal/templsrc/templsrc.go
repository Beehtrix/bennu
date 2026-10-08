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
	"github.com/bilus/bennu"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/livegen"
)

// Template is a template of a file, with its signature read.
type Template struct {
	Name   string
	Params []gosrc.Param
	Node   *parser.HTMLTemplate
}

func newTemplate(name string, params []gosrc.Param, node *parser.HTMLTemplate) Template {
	return Template{Name: name, Params: params, Node: node}
}

// ParseTemplate reads a template's name and parameters from its node.
func ParseTemplate(n *parser.HTMLTemplate) (Template, error) {
	name, list, ok := strings.Cut(n.Expression.Value, "(")
	if !ok {
		return Template{}, fmt.Errorf("template %q: no parameter list", n.Expression.Value)
	}
	name = strings.TrimSpace(name)
	params, err := gosrc.ParseParams(strings.TrimSuffix(strings.TrimSpace(list), ")"))
	if err != nil {
		return Template{}, fmt.Errorf("template %s: %w", name, err)
	}
	return newTemplate(name, params, n), nil
}

// BennuPkgName is the bennu package's name, as a template without an alias writes it.
var BennuPkgName = path.Base(reflect.TypeOf(bennu.App{}).PkgPath())

// LivegenPkgPath is the import path of the package the generated code calls.
var LivegenPkgPath = pkgPathOf(runtime.FuncForPC(reflect.ValueOf(livegen.Classes).Pointer()).Name())

// pkgPathOf cuts a function's package path out of its runtime name.
func pkgPathOf(funcName string) string { return funcName[:strings.LastIndex(funcName, ".")] }

// LivegenPkgName is that package's name, as the generated code writes it.
var LivegenPkgName = path.Base(LivegenPkgPath)

// livegenName matches a use of the livegen package's name.
var livegenName = regexp.MustCompile(`\b` + regexp.QuoteMeta(LivegenPkgName) + `\.`)

// NamesLivegen reports whether Go or templ text names the livegen package.
func NamesLivegen(text string) bool { return livegenName.MatchString(text) }

var ctxTypeName = reflect.TypeOf(bennu.Ctx{}).Name()

// IsCtx reports whether a parameter has the type bennu.Ctx, by value.
func IsCtx(p gosrc.Param) bool {
	return p.Type.Pkg == BennuPkgName && p.Type.Name == ctxTypeName && !p.Type.Pointer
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
