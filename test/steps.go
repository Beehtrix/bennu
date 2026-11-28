// Package test runs the steps of a page test on a live template, without a
// browser.
package test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/internal/event"
	"github.com/bilus/bennu/internal/livectx"
	"github.com/bilus/bennu/livegen"
	"github.com/bilus/bennu/pkg/cssq"
)

// HTML returns the inner HTML of the selector's element, or the whole page
// for "". A selector holds tags, ids and classes, joined by spaces or >.
func (v *View) HTML(tb testing.TB, selector string) string {
	inner, err := v.html(selector)
	if err != nil {
		tb.Helper()
		tb.Fatal(err)
	}
	return inner
}

// Click sends the element's phx-click event with its phx-value attributes,
// then renders again.
func (v *View) Click(tb testing.TB, selector string) {
	if err := v.click(selector); err != nil {
		tb.Helper()
		tb.Fatal(err)
	}
}

// Step reads an element's HTML (Op "want") or clicks it (Op "click").
type Step struct {
	Op  string `json:"op"`
	Sel string `json:"sel"`
}

// Result holds the HTML a "want" step read, or the step's error.
type Result struct {
	Got string `json:"got,omitempty"`
	Err string `json:"err,omitempty"`
}

// RunSteps joins the page and runs the steps. After a failed step, every
// later result repeats its error.
func RunSteps[T any](lv bennu.Ctx, page func(lv bennu.Ctx, state *T) (*livegen.Tree, error), state *T, steps []Step) []Result {
	results := make([]Result, len(steps))
	fail := func(from int, err error) []Result {
		for i := from; i < len(results); i++ {
			results[i] = Result{Err: err.Error(), Got: ""}
		}
		return results
	}
	if err := checkLv(lv); err != nil {
		return fail(0, err)
	}
	if page == nil {
		return fail(0, errors.New("test: RunSteps has no page"))
	}
	v := newView(livectx.Connect(lv), func(lv bennu.Ctx) (*livegen.Tree, error) { return page(lv, state) })
	v.state = state
	if err := v.join(); err != nil {
		return fail(0, err)
	}
	for i, s := range steps {
		var err error
		switch s.Op {
		case "want":
			results[i].Got, err = v.html(s.Sel)
		case "click":
			err = v.click(s.Sel)
		default:
			err = fmt.Errorf("test: unknown step %q", s.Op)
		}
		if err != nil {
			return fail(i, err)
		}
	}
	return results
}

// ComponentSteps renders a component without a Ctx and runs the steps. A
// "click" step fails.
func ComponentSteps(c templ.Component, steps []Step) []Result {
	results := make([]Result, len(steps))
	fail := func(from int, err error) []Result {
		for i := from; i < len(results); i++ {
			results[i] = Result{Err: err.Error(), Got: ""}
		}
		return results
	}
	if c == nil {
		return fail(0, errors.New("test: ComponentSteps has no component"))
	}
	var page bytes.Buffer
	if err := c.Render(templ.InitializeContext(context.Background()), &page); err != nil {
		return fail(0, fmt.Errorf("render: %w", err))
	}
	for i, s := range steps {
		if s.Op != "want" {
			return fail(i, fmt.Errorf("test: a plain component takes no %q step", s.Op))
		}
		el, err := findIn(page.String(), s.Sel)
		if err != nil {
			return fail(i, err)
		}
		results[i].Got = el.inner
	}
	return results
}

// html returns the inner HTML of the selector's element in the last render.
func (v *View) html(selector string) (string, error) {
	el, err := v.find(selector)
	return el.inner, err
}

// click dispatches the click event of the selector's element and renders again.
func (v *View) click(selector string) error {
	el, err := v.find(selector)
	if err != nil {
		return err
	}
	name, ok := el.attrs["phx-click"]
	if !ok || name == "" {
		return fmt.Errorf("test: the element %s has no phx-click value", selector)
	}
	values := map[string][]string{}
	for key, value := range el.attrs {
		if k, ok := strings.CutPrefix(key, "phx-value-"); ok {
			values[k] = []string{value}
		}
	}
	method, err := event.TargetMethod(name)
	if err != nil {
		return fmt.Errorf("event %s: %w", name, err)
	}
	if err := event.DispatchClientEvent(v.lv, v.state, event.NewClientEvent(method, values)); err != nil {
		return fmt.Errorf("event %s: %w", name, err)
	}
	_, err = v.rerender()
	return err
}

// element is an element of the rendered page: its attributes with their
// values unescaped, and its inner HTML as rendered.
type element struct {
	attrs map[string]string
	inner string
}

// find returns the selector's element of the last render.
func (v *View) find(selector string) (element, error) {
	if v.last == nil {
		return element{}, errors.New("test: the view has no render")
	}
	return findIn(string(v.last.MarshalHTML()), selector)
}

// findIn returns the selector's one element of the page, or the whole page
// as an element without attributes for the selector "". The page must be
// HTML as templ writes it, with an end tag for each element.
func findIn(page, selector string) (element, error) {
	if selector == "" {
		return element{inner: page, attrs: nil}, nil
	}
	sel, err := cssq.ParseSelector(selector)
	if err != nil {
		return element{}, fmt.Errorf("test: %w", err)
	}
	doc, err := cssq.ParseHTML(page)
	if err != nil {
		return element{}, fmt.Errorf("test: the page: %w in\n%s", err, page)
	}
	found := doc.Select(sel)
	switch len(found) {
	case 0:
		return element{}, fmt.Errorf("test: the page has no element %s in\n%s", selector, page)
	case 1:
		return newElement(found[0]), nil
	}
	return element{}, fmt.Errorf("test: the page has %d elements %s", len(found), selector)
}

// newElement returns the attributes and the inner HTML of an element of the
// page.
func newElement(e cssq.Element) element {
	attrs := map[string]string{}
	for _, a := range e.Attributes() {
		attrs[a.Name] = a.Value
	}
	return element{attrs: attrs, inner: e.InnerHTML()}
}
