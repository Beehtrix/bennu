package bennu_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"

	"github.com/bilus/bennu"
)

// docsServer serves the greeting page at /docs/hello with the assets and
// the socket of a new App.
func docsServer(t *testing.T, opts ...bennu.AppOption) *httptest.Server {
	t.Helper()
	app := bennu.NewApp(opts...)
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/docs/hello", greetingPage, mountGreeting))
	mux.Handle(app.Assets())
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// TestWithAssetsPath fetches the two client bundles at the addresses that
// the page names, as a browser does.
func TestWithAssetsPath(t *testing.T) {
	srv := docsServer(t, bennu.WithAssetsPath("/docs/static"))
	_, page := get(t, srv.URL+"/docs/hello")

	for _, bundle := range []string{"phoenix.min.js", "phoenix_live_view.min.js"} {
		src := match(t, `<script src="([^"]+/`+bundle+`)">`, []byte(page))
		if !strings.HasPrefix(src, "/docs/static/") {
			t.Errorf("the page names %s, want it under /docs/static/", src)
		}
		_, want := get(t, docsServer(t).URL+"/assets/"+bundle)
		status, got := get(t, srv.URL+src)
		if status != http.StatusOK || got != want {
			t.Errorf("GET %s answered %d with %d bytes, want 200 with the bundle's %d bytes", src, status, len(got), len(want))
		}
		if status, _ := get(t, srv.URL+"/assets/"+bundle); status != http.StatusNotFound {
			t.Errorf("GET /assets/%s answered %d, want 404", bundle, status)
		}
	}
}

// TestWithSocketPath joins over the socket address that the page gives
// its client.
func TestWithSocketPath(t *testing.T) {
	srv := docsServer(t, bennu.WithSocketPath("/docs/live"))
	_, page := get(t, srv.URL+"/docs/hello")

	socket := match(t, `LiveSocket\("([^"]+)"`, []byte(page))
	if socket != "/docs/live" {
		t.Errorf("the page gives its client the socket %s, want /docs/live", socket)
	}
	id, session := deadRender(t, srv.URL+"/docs/hello")
	if got := joinStatusAt(t, srv, socket, "/docs/hello", id, session); got != "ok" {
		t.Fatalf("the join over %s replied %q, want ok", socket, got)
	}

	_, resp, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+"/live/websocket?vsn=2.0.0", nil)
	if err == nil || resp == nil || resp.StatusCode != http.StatusNotFound {
		t.Errorf("a dial of /live/websocket ended with %v, want the status 404", err)
	}
}

// TestWithAssetsPath_Malformed and TestWithSocketPath_Malformed require a
// panic for a path that does not start with a slash or ends with one.
func TestWithAssetsPath_Malformed(t *testing.T) {
	testMalformedPath(t, func(path string) { bennu.WithAssetsPath(path) })
}

func TestWithSocketPath_Malformed(t *testing.T) {
	testMalformedPath(t, func(path string) { bennu.WithSocketPath(path) })
}

func testMalformedPath(t *testing.T, option func(path string)) {
	t.Helper()
	cases := []struct {
		path   string
		panics bool
	}{
		{path: "", panics: true},
		{path: "/", panics: true},
		{path: "docs/static", panics: true},
		{path: "/docs/static/", panics: true},
		{path: "/static", panics: false},
		{path: "/docs/static", panics: false},
	}
	for _, c := range cases {
		t.Run(c.path, func(t *testing.T) {
			defer func() {
				if got := recover() != nil; got != c.panics {
					t.Errorf("panicked: %v, want %v", got, c.panics)
				}
			}()
			option(c.path)
		})
	}
}
