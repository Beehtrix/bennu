// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package test_test

import (
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/internal/fixtures"
	"github.com/bilus/bennu/test"
)

// TestDeadRenderWritesTheHTML checks the dead render's HTML shows the count.
func TestDeadRenderWritesTheHTML(t *testing.T) {
	lv := bennu.NewCtx(t.Context(), "/clicker", &url.URL{Path: "/clicker"}, nil, false)
	c := fixtures.NewClicker(make(chan string, 1))
	if got := string(test.DeadRender(t, lv, fixtures.ClickerPage, c)); !strings.HasSuffix(got, ">0</button>") {
		t.Fatalf("DeadRender = %q, want the button with the count 0", got)
	}
}
