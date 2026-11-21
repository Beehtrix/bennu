package info_test

import (
	"slices"
	"testing"

	"github.com/bilus/bennu/internal/generator2/info"
)

// fieldNames returns the names of a path's steps. It fails the test for a
// step that is no field.
func fieldNames(t *testing.T, p info.Path) []string {
	t.Helper()
	var names []string
	for i, s := range p.Steps() {
		field, ok := s.(info.FieldStep)
		if !ok {
			t.Fatalf("step %d is a %T, want a FieldStep", i, s)
		}
		names = append(names, field.Name())
	}
	return names
}

func TestPath_ID(t *testing.T) {
	cases := []struct {
		name string
		path info.Path
		want string
	}{
		{name: "no step is the page's own id", path: info.NewPath(), want: ""},
		{name: "one field", path: info.NewPath(info.NewFieldStep("Left")), want: "Left"},
		{name: "a field of a field", path: info.NewPath(info.NewFieldStep("Left"), info.NewFieldStep("Inner")), want: "Left.Inner"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			id, ok := c.path.ID()
			if !ok || id.String() != c.want {
				t.Fatalf("got the id %q, %v; want %q", id.String(), ok, c.want)
			}
		})
	}
}

func TestPath_Steps(t *testing.T) {
	p := info.NewPath(info.NewFieldStep("Left"), info.NewFieldStep("Inner"))
	if names := fieldNames(t, p); !slices.Equal(names, []string{"Left", "Inner"}) {
		t.Fatalf("got the steps %v, want Left, Inner", names)
	}
	p.Steps()[0] = info.NewFieldStep("Other")
	if names := fieldNames(t, p); !slices.Equal(names, []string{"Left", "Inner"}) {
		t.Fatalf("a change of the returned steps changed the path: %v", names)
	}
	if steps := info.NewPath().Steps(); len(steps) != 0 {
		t.Fatalf("a path without steps returns %d steps", len(steps))
	}
}
