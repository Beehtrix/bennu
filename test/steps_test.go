package test_test

import (
	"context"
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
		_, err := io.WriteString(w, page)
		return err
	})
	cases := []struct {
		name     string
		selector string
		want     string
		err      string // a part of the step's error
	}{
		{name: "an id", selector: "#left", want: `<span class="count big">0</span><button phx-click="a">+</button>`},
		{name: "an element by its tag inside an id", selector: "#right button", want: "add"},
		{name: "an element by its class inside an id", selector: "#right .count", want: "7"},
		{name: "a class among several", selector: "#left .count", want: "0"},
		{name: "the same tag inside another id", selector: "#left button", want: "+"},
		{name: "no such element inside the id", selector: "#left i", err: "has no element #left i"},
		{name: "two such elements inside the id", selector: "#right i", err: "has 2 elements #right i"},
		{name: "no such id", selector: "#middle button", err: "has no element #middle"},
		{name: "a selector without an id", selector: "button", err: `the selector "button"`},
		{name: "a third step", selector: "#right span .count", err: `the selector "#right span .count"`},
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
