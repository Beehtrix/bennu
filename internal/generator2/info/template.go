package info

// Template describes one template function.
type Template struct {
	decl FunctionDecl[Templ]
}

func newTemplate(decl FunctionDecl[Templ]) Template {
	return Template{decl: decl}
}

// Decl returns the template's declaration.
func (t Template) Decl() FunctionDecl[Templ] {
	return t.decl
}

// IsLive reports whether the template's first parameter is the runtime's
// Ctx, under any name or alias.
func (t Template) IsLive() bool {
	return len(t.decl.params) > 0 && t.decl.params[0].Type().IsRuntimeCtx()
}

// Ctx returns a live template's Ctx parameter. It reports false for a
// plain template and for a Ctx without a name.
func (t Template) Ctx() (Param, bool) {
	if !t.IsLive() || !isName(t.decl.params[0].name) {
		return zeroParam, false
	}
	return t.decl.params[0], true
}

// State returns a live template's state: the parameter after the Ctx, when
// it is a pointer with a name. It reports false for any other template,
// and for one without a Ctx to name.
func (t Template) State() (Param, bool) {
	if _, ok := t.Ctx(); !ok || len(t.decl.params) < 2 {
		return zeroParam, false
	}
	state := t.decl.params[1]
	if _, pointer := state.Type().(Pointer); !pointer || !isName(state.name) {
		return zeroParam, false
	}
	return state, true
}

// isName reports whether a parameter's name is one that code can use.
func isName(name string) bool {
	return name != "" && name != "_"
}

// zeroTemplate is the result beside false: the package knows no such template.
var zeroTemplate Template
