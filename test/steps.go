package test

import (
	"errors"
	"fmt"
	"html"
	"regexp"
	"strings"
	"testing"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/internal/event"
	"github.com/bilus/bennu/internal/livectx"
	"github.com/bilus/bennu/livegen"
)

// HTML returns the inner HTML of the element with the selector in the last
// render. A selector is "#" and an element's id.
//
//	<p id="n">0</p>
//
//	v.HTML(t, "#n")    "0"
func (v *View) HTML(tb testing.TB, selector string) string {
	inner, err := v.html(selector)
	if err != nil {
		tb.Helper()
		tb.Fatal(err)
	}
	return inner
}

// Click sends the click event of the element with the selector, as the
// client sends it: the event's name is the element's phx-click value in the
// last render, and each phx-value-K attribute gives the value K. The event
// runs through the page's dispatch table, and the view renders again.
//
//	<button id="warm" phx-click="SetTemperature" phx-value-degrees="72">
//
//	v.Click(t, "#warm")    runs the table's entry SetTemperature with degrees=72
func (v *View) Click(tb testing.TB, selector string) {
	if err := v.click(selector); err != nil {
		tb.Helper()
		tb.Fatal(err)
	}
}

// Step is one step of a scenario on a joined page.
//
//	{Op: "want", Sel: "#n"}       reads the element's inner HTML
//	{Op: "click", Sel: "#inc"}    sends the element's click event
type Step struct {
	Op  string `json:"op"`
	Sel string `json:"sel"`
}

// Result is the outcome of a step: the inner HTML that a "want" step read,
// or the step's error.
type Result struct {
	Got string `json:"got,omitempty"`
	Err string `json:"err,omitempty"`
}

// RunSteps joins the page for the state and runs the steps in order, with
// one result per step. It stops at the first error: that step and every
// later one get the error's text. A program outside a Go test runs a page
// this way, such as the driver of a generated module.
func RunSteps[T any](lv bennu.Ctx, page func(lv bennu.Ctx, state *T) (*livegen.Tree, error), state *T, steps []Step) []Result {
	results := make([]Result, len(steps))
	fail := func(from int, err error) []Result {
		for i := from; i < len(results); i++ {
			results[i] = Result{Err: err.Error()}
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
		return err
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

var (
	startTag  = regexp.MustCompile(`<([a-zA-Z][a-zA-Z0-9-]*)((?:\s+[^<>]*)?)>`)
	attribute = regexp.MustCompile(`([^\s="/]+)(?:="([^"]*)")?`)
)

// voidElements have no end tag.
var voidElements = map[string]bool{"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true, "img": true, "input": true, "link": true, "meta": true, "source": true, "track": true, "wbr": true}

// find returns the one element of the last render with the selector's id.
// It reads the HTML that the runtime writes: attribute values in double
// quotes, with < and > escaped inside them.
func (v *View) find(selector string) (element, error) {
	id, ok := strings.CutPrefix(selector, "#")
	if !ok || id == "" {
		return element{}, fmt.Errorf("test: the selector %q is no # with an id", selector)
	}
	if v.last == nil {
		return element{}, errors.New("test: the view has no render")
	}
	page := string(v.last.MarshalHTML())
	var found []element
	for _, m := range startTag.FindAllStringSubmatchIndex(page, -1) {
		name, attrText := page[m[2]:m[3]], page[m[4]:m[5]]
		attrs := map[string]string{}
		for _, a := range attribute.FindAllStringSubmatch(attrText, -1) {
			attrs[a[1]] = html.UnescapeString(a[2])
		}
		if attrs["id"] != id {
			continue
		}
		el := element{attrs: attrs}
		if !voidElements[strings.ToLower(name)] && !strings.HasSuffix(attrText, "/") {
			inner, err := innerHTML(page[m[1]:], name)
			if err != nil {
				return element{}, fmt.Errorf("test: the element %s: %w", selector, err)
			}
			el.inner = inner
		}
		found = append(found, el)
	}
	switch len(found) {
	case 1:
		return found[0], nil
	case 0:
		return element{}, fmt.Errorf("test: the page has no element %s in\n%s", selector, page)
	}
	return element{}, fmt.Errorf("test: the page has %d elements %s", len(found), selector)
}

// innerHTML returns the text before the end tag that closes an element of
// the name, where rest starts after the element's start tag. Elements of
// the same name inside it count with their own end tags.
func innerHTML(rest, name string) (string, error) {
	tag := regexp.MustCompile(`(?i)<(/?)` + regexp.QuoteMeta(name) + `(?:\s[^<>]*)?>`)
	depth := 1
	for _, m := range tag.FindAllStringSubmatchIndex(rest, -1) {
		if rest[m[2]:m[3]] == "/" {
			depth--
		} else if !strings.HasSuffix(rest[m[0]:m[1]], "/>") {
			depth++
		}
		if depth == 0 {
			return rest[:m[0]], nil
		}
	}
	return "", fmt.Errorf("no end tag </%s>", name)
}
