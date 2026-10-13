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
	"github.com/bilus/bennu/internal/interpreter"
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
	lv := interpreter.NewCtx(t.Context(), "/", &url.URL{Path: "/"}, nil, false)
	p := form.New(person{Name: "Ada"})
	p.Name = "Grace"
	livegen.For(lv, &p, form.Sync)
	if got := p.Text("name"); got != "Grace" {
		t.Fatalf("the text is %q, want Grace", got)
	}
}

// TestForWarnsWhenItCannotSync checks that For warns on each failed sync and still names the form.
func TestForWarnsWhenItCannotSync(t *testing.T) {
	var logs bytes.Buffer
	defaultLogger := slog.Default()
	t.Cleanup(func() { slog.SetDefault(defaultLogger) })
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	lv := interpreter.NewCtx(t.Context(), "/", &url.URL{Path: "/"}, nil, false)
	var p person
	var f profile
	failing := func(form.Struct) error { return errors.New("no reader") }
	names := []string{
		livegen.For(lv, &p, failing),
		livegen.For(lv, &f, form.Sync),
		livegen.For[person, form.Struct](lv, &p, nil),
	}
	if want := []string{"person", "profile", "person"}; !slices.Equal(names, want) {
		t.Fatalf("For gave %q, want %q", names, want)
	}
	if n := strings.Count(logs.String(), "livegen.For cannot sync the form"); n != 3 {
		t.Fatalf("For warned %d times, want 3:\n%s", n, logs.String())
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
	if got := livegen.For(lv, &b, form.Sync); got != "box" {
		t.Fatalf("For gave %q, want box", got)
	}
}

// TestForGivesAnUnnamedTypeTheID checks a form of an unnamed struct type.
func TestForGivesAnUnnamedTypeTheID(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/", &url.URL{Path: "/"}, nil, false)
	var anon struct{ form.Form }
	if got := livegen.For(lv.WithID("form1"), &anon, form.Sync); got != "form1" {
		t.Fatalf("For gave %q, want form1", got)
	}
}

// TestForNamesTheFieldType checks =For= names a field by its type.
func TestForNamesTheFieldType(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/", &url.URL{Path: "/"}, nil, false)
	var f profile
	noSync := func(*profile) error { return nil }
	if got := livegen.For(lv, &f, noSync); got != "profile" {
		t.Fatalf("For gave %q, want profile", got)
	}
	if got := livegen.For(lv.WithID("form1"), &f, noSync); got != "form1/profile" {
		t.Fatalf("For under an id gave %q, want form1/profile", got)
	}
}
