// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/form"
	bennutest "github.com/bilus/bennu/test"
)

type values map[string][]string

func (v values) Value(name string) (string, bool) {
	xs, ok := v[name]
	if len(xs) == 0 {
		return "", ok
	}
	return xs[len(xs)-1], ok
}

func (v values) List(name string) ([]string, bool) {
	xs, ok := v[name]
	return xs, ok
}

func decode(t *testing.T, f form.Struct, v values) {
	t.Helper()
	if err := form.Decode(f, v); err != nil {
		t.Fatal(err)
	}
	if err := form.Validate(f); err != nil {
		t.Fatal(err)
	}
}

func TestCustomRule(t *testing.T) {
	p := &profile{}
	decode(t, p, values{"email": {"banned@example.com"}, "age": {"thirty"}})
	if p.Parsed() || p.Text("age") != "thirty" || p.Error("age") != "must be a whole number" {
		t.Fatal("malformed age lost its text or error")
	}
	if p.Error("email") != "" {
		t.Fatal("custom rule ran before every input parsed")
	}
	decode(t, p, values{"email": {"banned@example.com"}, "age": {"30"}})
	if p.Error("email") != "is not allowed" {
		t.Fatalf("email error = %q", p.Error("email"))
	}
}

func TestSave(t *testing.T) {
	s := &signup{}
	lv := bennu.NewCtx(t.Context(), "/signup", &url.URL{Path: "/signup"}, nil, false)
	v := values{"name": {"  Al  "}, "email": {"ada@example.com"}, "age": {"30"}, "nickname": {""}, "agree": {"false", "true"}}
	decode(t, &s.Profile, v)
	if err := form.Update(&s.Profile, func() { s.Save(lv) }); err != nil {
		t.Fatal(err)
	}
	if s.Saved != "" || s.Profile.Text("name") != "Al" || s.Profile.Error("name") != "must have at least 3 characters" {
		t.Fatal("trimmed short name was not rejected")
	}
	if s.Profile.Nickname != nil {
		t.Fatal("empty optional input is not nil")
	}
	v["name"] = []string{"  Ada  "}
	decode(t, &s.Profile, v)
	if err := form.Update(&s.Profile, func() { s.Save(lv) }); err != nil {
		t.Fatal(err)
	}
	if s.Saved != "Ada <ada@example.com>" || s.Profile.Text("name") != "" || s.Profile.HasErrors() {
		t.Fatalf("save/reset failed: saved %q, name %q", s.Saved, s.Profile.Text("name"))
	}
}

func TestUsedAndOptional(t *testing.T) {
	p := &profile{}
	decode(t, p, values{"name": {"Ada"}, "email": {""}, "_unused_email": {""}, "nickname": {"Countess"}})
	if p.Used("email") || p.Error("email") != "" {
		t.Fatal("untouched email has an error")
	}
	if p.Nickname == nil || *p.Nickname != "Countess" {
		t.Fatal("optional input did not decode")
	}
	decode(t, p, values{"name": {""}, "email": {""}, "age": {""}, "agree": {"false"}})
	if !p.Blank("age") || p.Error("age") != "is required" || p.Error("agree") != "must be selected" {
		t.Fatal("required inputs accepted empty values")
	}
}

func TestGroups(t *testing.T) {
	p := &preferences{}
	decode(t, p, values{"colors[]": {""}, "finish[]": {""}, "shade": {""}})
	if p.Error("colors[]") != "must have at least one selected" || p.Error("finish[]") != "must have at least one selected" || p.Error("shade") != "is required" {
		t.Fatal("empty groups were accepted")
	}
	decode(t, p, values{"colors[]": {"", "red", "", "blue"}, "finish[]": {"", "matte"}, "shade": {"", "dark"}})
	if p.HasErrors() || len(p.Colors) != 2 || p.Gloss || !p.Matte || p.Shade != dark {
		t.Fatal("group selections did not decode")
	}
}

func TestRowsAndSeed(t *testing.T) {
	lv := bennu.NewCtx(t.Context(), "/signup", &url.URL{Path: "/signup"}, nil, false)
	s, err := mountSignup(lv)
	if err != nil {
		t.Fatal(err)
	}
	s.Load(lv)
	if s.Profile.Text("age") != "30" || s.Profile.Text("name") != "Ada Lovelace" {
		t.Fatal("seeded inputs are empty")
	}
	first, second := s.Items[0], s.Items[1]
	decode(t, &first.Edit, values{"title": {""}})
	first.Save(lv)
	if first.Title != "Read the guide" || second.Edit.Text("title") != "Try the example" {
		t.Fatal("invalid edit changed a saved title or another row")
	}
	first.Undo(lv)
	if first.Edit.HasErrors() || first.Edit.Text("title") != first.Title {
		t.Fatal("undo did not restore the form")
	}
	decode(t, &second.Edit, values{"title": {"Ship the example"}})
	second.Save(lv)
	if second.Title != "Ship the example" || first.Title != "Read the guide" {
		t.Fatal("row save did not stay in its row")
	}
}

func TestRenderersAgree(t *testing.T) {
	lv := bennu.NewCtx(t.Context(), "/signup", &url.URL{Path: "/signup"}, nil, false)
	s, err := mountSignup(lv)
	if err != nil {
		t.Fatal(err)
	}
	for _, seeded := range []bool{false, true} {
		if seeded {
			s.Load(lv)
		}
		var html strings.Builder
		if err := signupPage(lv, s).Render(lv, &html); err != nil {
			t.Fatal(err)
		}
		if got := string(bennutest.DeadRender(t, lv, signupPageTree, s)); got != html.String() {
			t.Fatalf("renderers differ, seeded=%v", seeded)
		}
	}
}

func TestStart(t *testing.T) {
	lv := bennu.NewCtx(t.Context(), "/start", &url.URL{Path: "/start"}, nil, false)
	s, err := mountStart(lv)
	if err != nil {
		t.Fatal(err)
	}
	decode(t, &s.Profile, values{"name": {"Ada"}})
	s.Save(lv)
	if s.Saved != "Hello, Ada" || s.Profile.Text("name") != "Ada" {
		t.Fatal("submit lost the name or greeting")
	}
	var html strings.Builder
	if err := startPage(lv, s).Render(lv, &html); err != nil {
		t.Fatal(err)
	}
	if got := string(bennutest.DeadRender(t, lv, startPageTree, s)); got != html.String() {
		t.Fatal("start renderers differ")
	}
}
