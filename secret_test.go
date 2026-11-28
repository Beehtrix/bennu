package bennu_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"

	"github.com/bilus/bennu"
)

// greetingServer serves the greeting page and the socket of a new App
// with the secret.
func greetingServer(t *testing.T, secret []byte) *httptest.Server {
	t.Helper()
	app := bennu.NewApp(bennu.WithSessionSecret(secret))
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/hello", greetingPage, mountGreeting))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// joinStatus joins the page on srv with a dead render's ID and session
// token, and returns the reply's status.
func joinStatus(t *testing.T, srv *httptest.Server, id, session string) string {
	t.Helper()
	return joinStatusAt(t, srv, "/live", "/hello", id, session)
}

// joinStatusAt joins the page at pagePath over the socket at socketPath,
// the path that the page gives its client, and returns the reply's status.
func joinStatusAt(t *testing.T, srv *httptest.Server, socketPath, pagePath, id, session string) string {
	t.Helper()
	conn, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+socketPath+"/websocket?vsn=2.0.0", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	join := fmt.Sprintf(`["1","1","lv:%s","phx_join",{"session":%q,"url":%q}]`,
		id, session, srv.URL+pagePath)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(join)); err != nil {
		t.Fatal(err)
	}
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	var frame [5]json.RawMessage
	if err := json.Unmarshal(data, &frame); err != nil {
		t.Fatal(err)
	}
	var reply struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(frame[4], &reply); err != nil {
		t.Fatal(err)
	}
	return reply.Status
}

// TestWithSessionSecret joins on one App with a token that another App
// with the same secret signed, as after a restart or behind a load balancer.
func TestWithSessionSecret(t *testing.T) {
	secret := bytes.Repeat([]byte("k"), 32)
	first := greetingServer(t, secret)
	second := greetingServer(t, secret)

	id, session := deadRender(t, first.URL+"/hello")

	if got := joinStatus(t, second, id, session); got != "ok" {
		t.Fatalf("the join on the second App replied %q, want ok", got)
	}
}

// TestWithSessionSecret_AnotherSecret rejects a token that an App with
// another secret signed.
func TestWithSessionSecret_AnotherSecret(t *testing.T) {
	first := greetingServer(t, bytes.Repeat([]byte("k"), 32))
	second := greetingServer(t, bytes.Repeat([]byte("j"), 32))

	id, session := deadRender(t, first.URL+"/hello")

	if got := joinStatus(t, second, id, session); got != "error" {
		t.Fatalf("the join on the second App replied %q, want error", got)
	}
}

// TestWithSessionSecret_CallerChangesTheSlice keeps the secret that the
// caller passed, whatever the caller writes to its slice afterwards.
func TestWithSessionSecret_CallerChangesTheSlice(t *testing.T) {
	secret := bytes.Repeat([]byte("k"), 32)
	first := greetingServer(t, secret)
	clear(secret)
	second := greetingServer(t, bytes.Repeat([]byte("k"), 32))

	id, session := deadRender(t, first.URL+"/hello")

	if got := joinStatus(t, second, id, session); got != "ok" {
		t.Fatalf("the join on the second App replied %q, want ok", got)
	}
}

// TestWithSessionSecret_Short requires a panic for a secret under 32 bytes,
// which is most often a setting that is missing.
func TestWithSessionSecret_Short(t *testing.T) {
	cases := []struct {
		name   string
		secret []byte
		panics bool
	}{
		{name: "nil", secret: nil, panics: true},
		{name: "empty", secret: []byte{}, panics: true},
		{name: "31 bytes", secret: bytes.Repeat([]byte("k"), 31), panics: true},
		{name: "32 bytes", secret: bytes.Repeat([]byte("k"), 32), panics: false},
		{name: "64 bytes", secret: bytes.Repeat([]byte("k"), 64), panics: false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			defer func() {
				if got := recover() != nil; got != c.panics {
					t.Errorf("panicked: %v, want %v", got, c.panics)
				}
			}()
			bennu.NewApp(bennu.WithSessionSecret(c.secret))
		})
	}
}
