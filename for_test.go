// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package bennu_test

import (
	"net/url"
	"testing"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/form"
	"github.com/bilus/bennu/internal/interpreter"
	"github.com/bilus/bennu/livegen"
)

// person is a form with one input.
type person struct {
	form.Form
	Name string `form:"name"`
}

// The event of a generated entry is the values Decode reads.
var _ form.Values = livegen.Event{}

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

// box is a form of a generic type.
type box[T any] struct {
	form.Form
	Item T
}

// TestForDropsTheTypeArguments checks a form of a generic type.
func TestForDropsTheTypeArguments(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/", &url.URL{Path: "/"}, nil, false)
	var b box[int]
	if got := bennu.For(lv, &b); got != "box" {
		t.Fatalf("For gave %q, want box", got)
	}
}

// TestForGivesAnUnnamedTypeTheID checks a form of an unnamed struct type.
func TestForGivesAnUnnamedTypeTheID(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/", &url.URL{Path: "/"}, nil, false)
	var anon struct{ form.Form }
	if got := bennu.For(lv.WithID("form1"), &anon); got != "form1" {
		t.Fatalf("For gave %q, want form1", got)
	}
}
