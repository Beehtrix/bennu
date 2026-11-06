package form

import "github.com/bilus/bennu/internal/_sugar2/scope"

// formPkgName names the form package in templates rewritten by the sugar.
const formPkgName = "_form"

// Desugar replaces the for expression with a livegen.For call using the template's ctx:
// for example, livegen.For(lv, &s.Profile, _form.Sync).
func (f Form) Desugar() {
	lv, _ := f.Scope.Find(scope.Context(nil))
	f.update(generateFormForField(lv.Name, f.ForField()))
}

// Desugar replaces the value with a call to the form's Text method, passing the input name, for example s.Profile.Text("age").
func (in Input) Desugar() {
	in.update(generateInputText(in.FormFor, in.Name))
}
