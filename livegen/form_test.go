// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livegen_test

import (
	"bytes"
	"errors"
	"log/slog"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/bilus/bennu/form"
	"github.com/bilus/bennu/internal/livectx"
	"github.com/bilus/bennu/livegen"
)

// person is a form with one input.
type person struct {
	form.Form
	Name string `form:"name"`
}

// profile is a struct that is not a form.
type profile struct{}

// TestForSyncsTheForm checks a field set outside the form's events.
func TestForSyncsTheForm(t *testing.T) {
	lv := livectx.New(t.Context(), "/", &url.URL{Path: "/"}, nil, false)
	p := form.New(person{Name: "Ada"})
	p.Name = "Grace"
	livegen.For(lv, &p, form.Sync)
	if got := p.Text("name"); got != "Grace" {
		t.Fatalf("the text is %q, want Grace", got)
	}
}

// TestForWarnsWhenItCannotSync checks that For warns on each failed sync and still gives lv's id.
func TestForWarnsWhenItCannotSync(t *testing.T) {
	var logs bytes.Buffer
	defaultLogger := slog.Default()
	t.Cleanup(func() { slog.SetDefault(defaultLogger) })
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	lv := livectx.New(t.Context(), "/", &url.URL{Path: "/"}, nil, false)
	var p person
	var f profile
	failing := func(form.Struct) error { return errors.New("no reader") }
	names := []string{
		livegen.For(lv, &p, failing),
		livegen.For(lv, &f, form.Sync),
		livegen.For[person, form.Struct](lv, &p, nil),
	}
	if want := []string{"", "", ""}; !slices.Equal(names, want) {
		t.Fatalf("For gave %q, want %q", names, want)
	}
	if n := strings.Count(logs.String(), "livegen.For cannot sync the form"); n != 3 {
		t.Fatalf("For warned %d times, want 3:\n%s", n, logs.String())
	}
}

// TestForGivesTheID checks =For= gives lv's id, the page's empty one included.
func TestForGivesTheID(t *testing.T) {
	lv := livectx.New(t.Context(), "/", &url.URL{Path: "/"}, nil, false)
	var f profile
	noSync := func(*profile) error { return nil }
	if got := livegen.For(lv, &f, noSync); got != "" {
		t.Fatalf("For gave %q on the page, want the empty id", got)
	}
	if got := livegen.For(lv.WithField("form1"), &f, noSync); got != "form1" {
		t.Fatalf("For under an id gave %q, want form1", got)
	}
}
