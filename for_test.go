// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package bennu_test

import (
	"net/url"
	"testing"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/form"
	"github.com/bilus/bennu/internal/interpreter"
)

// person is a form with one input.
type person struct {
	form.Form
	Name string `form:"name"`
}

// TestForSyncsTheForm checks a field set outside the form's events.
func TestForSyncsTheForm(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/", &url.URL{Path: "/"}, nil, false)
	p := form.New(person{Name: "Ada"})
	p.Name = "Grace"
	bennu.For(lv, &p)
	if got := p.Text("name"); got != "Grace" {
		t.Fatalf("the text is %q, want Grace", got)
	}
}
