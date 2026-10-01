// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bilus/live-templ/devtool"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/live/internal/fixtures"
)

// failingServer serves the socket and /probe with a failing mount.
// The mount panics when panics is true. Otherwise it returns an error.
func failingServer(t *testing.T, panics bool, opts ...live.AppOption) *httptest.Server {
	t.Helper()
	app := live.NewApp(opts...)
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/probe", fixtures.DevProbePage, func(live.Ctx) (*fixtures.DevProbe, error) {
		if panics {
			panic("boom")
		}
		return nil, errors.New("password rejected")
	}))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// get returns the HTTP status and body from url.
func get(t *testing.T, url string) (int, string) {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(body)
}

// TestAFailedDeadRenderHidesTheError checks that HTTP returns status 500 and
// the reason phrase without the failed mount's text.
func TestAFailedDeadRenderHidesTheError(t *testing.T) {
	status, body := get(t, failingServer(t, false).URL+"/probe")
	if status != http.StatusInternalServerError || body != "Internal Server Error" {
		t.Fatalf("GET answered %d %q, want 500 Internal Server Error", status, body)
	}
}

// TestAFailedDeadRenderShowsDevtools requires a development response with
// status 500 and devtools' crash panel, and rejects a main container.
func TestAFailedDeadRenderShowsDevtools(t *testing.T) {
	status, body := get(t, failingServer(t, true, devtool.Enable()).URL+"/probe")
	if status != http.StatusInternalServerError || !strings.Contains(body, "live-templ-devtools-crash") ||
		!strings.Contains(body, "panic: boom") || strings.Contains(body, "data-phx-main") {
		t.Fatalf("GET answered %d %s, want 500 with devtools' crash panel and no main container", status, body)
	}
}
