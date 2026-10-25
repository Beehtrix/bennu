//go:build qudy || generate

package form

import "github.com/bilus/bennu/internal/templsrc"

//go:generate qudy -runtime -o form_qudy_gen.go form_qudy.go

// generateFormForField writes a livegen.For call for the form field and its sync, as in livegen.For(lv, &s.Profile, _form.Sync).
func generateFormForField(lv, field string) string {
	return qudyCapture(func() {
		//`~{templsrc.LivegenPkgName}.For(~lv, &~field, ~{formPkgName}.Sync)\
	})
}

// generateInputText writes a call to the form's Text method with the input name, such as s.Profile.Text("age").
func generateInputText(field, name string) string {
	return qudyCapture(func() {
		//`~{field}.Text(~"name)\
	})
}
