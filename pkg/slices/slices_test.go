package slices_test

import (
	"strconv"
	"testing"

	"github.com/bilus/bennu/pkg/slices"
)

func TestMap(t *testing.T) {
	cases := []struct {
		name string
		in   []int
		want []string
	}{
		{name: "nil", in: nil, want: nil},
		{name: "empty", in: []int{}, want: []string{}},
		{name: "one element", in: []int{7}, want: []string{"7"}},
		{name: "several elements keep their order", in: []int{3, 1, 2}, want: []string{"3", "1", "2"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := slices.Map(c.in, strconv.Itoa)
			if (got == nil) != (c.want == nil) || len(got) != len(c.want) {
				t.Fatalf("got %#v, want %#v", got, c.want)
			}
			for i := range got {
				if got[i] != c.want[i] {
					t.Errorf("got %#v, want %#v", got, c.want)
				}
			}
		})
	}
}
