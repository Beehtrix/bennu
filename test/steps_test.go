package test_test

import (
	"context"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/bilus/bennu/test"
)

func TestComponentSteps_Selector(t *testing.T) {
	const page = `<div id="left"><span class="count big">0</span><button phx-click="a">+</button></div>` +
		`<div id="right"><span class="count">7</span><button phx-click="b">add</button><i>x</i><i>y</i></div>`
	component := templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, page); err != nil {
			return fmt.Errorf("write the page: %w", err)
		}
		return nil
	})
	cases := []struct {
		name     string
		selector string
		want     string
		err      string // a part of the step's error
	}{
		{name: "an id", selector: "#left", want: `<span class="count big">0</span><button phx-click="a">+</button>`, err: ""},
		{name: "an element by its tag inside an id", selector: "#right button", want: "add", err: ""},
		{name: "an element by its class inside an id", selector: "#right .count", want: "7", err: ""},
		{name: "a class among several", selector: "#left .count", want: "0", err: ""},
		{name: "the same tag inside another id", selector: "#left button", want: "+", err: ""},
		{name: "no such element inside the id", selector: "#left i", err: "has no element #left i", want: ""},
		{name: "two such elements inside the id", selector: "#right i", err: "has 2 elements #right i", want: ""},
		{name: "no such id", selector: "#middle button", err: "has no element #middle", want: ""},
		{name: "a class alone", selector: ".big", want: "0", err: ""},
		{name: "a child", selector: "#right > span", want: "7", err: ""},
		{name: "a tag of several elements", selector: "button", err: "has 2 elements button", want: ""},
		{name: "an unsupported selector", selector: "#right :first-child", err: `the selector "#right :first-child"`, want: ""},
		{name: "the whole page", selector: "", want: page, err: ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := test.ComponentSteps(component, []test.Step{{Op: "want", Sel: c.selector}})[0]
			if c.err != "" {
				if !strings.Contains(got.Err, c.err) {
					t.Fatalf("got the error %q, want one with %q", got.Err, c.err)
				}
				return
			}
			if got.Err != "" || got.Got != c.want {
				t.Fatalf("got %q with the error %q, want %q", got.Got, got.Err, c.want)
			}
		})
	}
}

func TestComponentSteps_MalformedPage(t *testing.T) {
	component := templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, `<div id="a"><p>x</div>`); err != nil {
			return fmt.Errorf("write the page: %w", err)
		}
		return nil
	})
	got := test.ComponentSteps(component, []test.Step{{Op: "want", Sel: "#a"}})[0]
	if want := "</div> closes <p>"; !strings.Contains(got.Err, want) {
		t.Fatalf("got the error %q, want one with %q", got.Err, want)
	}
}
