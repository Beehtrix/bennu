package phoenix_test

import (
	"testing"

	"github.com/bilus/bennu/internal/phoenix"
)

func TestKindOfBinding(t *testing.T) {
	cases := []struct {
		name string
		want phoenix.BindingKind
	}{
		{"phx-click", phoenix.EventBinding},
		{"phx-click-away", phoenix.EventBinding},
		{"phx-submit", phoenix.EventBinding},
		{"phx-window-keydown", phoenix.EventBinding},
		{"phx-viewport-bottom", phoenix.EventBinding},
		{"phx-auto-recover", phoenix.EventBinding},
		{"phx-mounted", phoenix.CommandBinding},
		{"phx-disconnected", phoenix.CommandBinding},
		{"phx-value-id", phoenix.ParamBinding},
		{"phx-value-user-id", phoenix.ParamBinding},
		{"phx-target", phoenix.OptionBinding},
		{"phx-debounce", phoenix.OptionBinding},
		{"phx-trigger-action", phoenix.OptionBinding},
		{"phx-value-", phoenix.UnknownBinding},
		{"phx-clck", phoenix.UnknownBinding},
		{"phx-window-click", phoenix.UnknownBinding},
		{"phx-Click", phoenix.UnknownBinding},
		{"phx-", phoenix.UnknownBinding},
		{"title", phoenix.NoBinding},
		{"", phoenix.NoBinding},
	}
	for _, c := range cases {
		if got := phoenix.KindOfBinding(c.name); got != c.want {
			t.Errorf("KindOfBinding(%q) is %d, want %d", c.name, got, c.want)
		}
	}
}
