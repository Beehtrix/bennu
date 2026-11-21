package test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/internal/event"
	"github.com/bilus/bennu/internal/livectx"
	"github.com/bilus/bennu/livegen"
)

// HTML returns the inner HTML of the selector's element, or the whole page
// for "". A selector is #id, #id tag or #id .class.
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

// ComponentSteps renders a component without a Ctx and runs the steps. A
// "click" step fails.
func ComponentSteps(c templ.Component, steps []Step) []Result {
	results := make([]Result, len(steps))
	fail := func(from int, err error) []Result {
		for i := from; i < len(results); i++ {
			results[i] = Result{Err: err.Error()}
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

// find returns the selector's element of the last render.
func (v *View) find(selector string) (element, error) {
	if v.last == nil {
		return element{}, errors.New("test: the view has no render")
	}
	return findIn(string(v.last.MarshalHTML()), selector)
}

// findIn returns the selector's one element of the page, or the whole page
// as an element without attributes for the selector "". It reads the HTML
// that the runtime and templ write: attribute values in double quotes, with
// < and > escaped inside them.
//
//	#right            the element with the id right
//	#right button     the one button inside it
//	#right .count     the one element with the class count inside it
func findIn(page, selector string) (element, error) {
	if selector == "" {
		return element{inner: page}, nil
	}
	steps := strings.Fields(selector)
	if len(steps) == 0 || len(steps) > 2 || len(steps[0]) < 2 || steps[0][0] != '#' {
		return element{}, fmt.Errorf("test: the selector %q is no # with an id, alone or before one tag or .class", selector)
	}
	id := steps[0][1:]
	el, err := findOne(page, steps[0], func(_ string, attrs map[string]string) bool { return attrs["id"] == id })
	if err != nil || len(steps) == 1 {
		return el, err
	}
	return findOne(el.inner, selector, matchInside(steps[1]))
}

// matchInside returns the test of a selector's second step: a tag's name,
// or a class behind a dot.
func matchInside(step string) func(name string, attrs map[string]string) bool {
	if class, ok := strings.CutPrefix(step, "."); ok {
		return func(_ string, attrs map[string]string) bool {
			return slices.Contains(strings.Fields(attrs["class"]), class)
		}
	}
	return func(name string, _ map[string]string) bool { return strings.EqualFold(name, step) }
}

// findOne returns the one element of the HTML that passes the test. The
// selector names the element in an error.
func findOne(page, selector string, match func(name string, attrs map[string]string) bool) (element, error) {
	var found []element
	for _, m := range startTag.FindAllStringSubmatchIndex(page, -1) {
		name, attrText := page[m[2]:m[3]], page[m[4]:m[5]]
		attrs := map[string]string{}
		for _, a := range attribute.FindAllStringSubmatch(attrText, -1) {
			attrs[a[1]] = html.UnescapeString(a[2])
		}
		if !match(name, attrs) {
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
