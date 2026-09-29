// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/bilus/live-templ/devtool"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/live/internal/fixtures"
	"github.com/bilus/live-templ/wire"
)

// devServer serves the probe at /probe, whose mount warns when warn is set.
func devServer(t *testing.T, warn bool, opts ...live.AppOption) *httptest.Server {
	t.Helper()
	app := live.NewApp(opts...)
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/probe", fixtures.DevProbePage, func(lv live.Ctx) (*fixtures.DevProbe, error) {
		if warn {
			lv.Warn("mounted")
		}
		return fixtures.NewDevProbe(), nil
	}))
	mux.Handle(app.Socket())
	mux.Handle(app.Assets())
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// fetch returns the body of a GET of url.
func fetch(t *testing.T, url string) string {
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
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET %s answered %d", url, res.StatusCode)
	}
	return string(body)
}

// dial opens the server's socket.
func dial(t *testing.T, srv *httptest.Server) *websocket.Conn {
	t.Helper()
	conn, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+"/live/websocket?vsn=2.0.0", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

// send writes a frame as JSON text.
func send(t *testing.T, conn *websocket.Conn, frame string) {
	t.Helper()
	if err := conn.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
		t.Fatal(err)
	}
}

// next reads frames until one on the topic, within two seconds.
func next(t *testing.T, conn *websocket.Conn, topic string) wire.Frame {
	t.Helper()
	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("no frame on %s: %v", topic, err)
		}
		var f wire.Frame
		if err := json.Unmarshal(data, &f); err != nil {
			t.Fatal(err)
		}
		if f.Topic == topic {
			return f
		}
	}
}

// joinProbe dead-renders the probe, joins it and returns its topic.
func joinProbe(t *testing.T, srv *httptest.Server, conn *websocket.Conn) string {
	t.Helper()
	id, session := deadRender(t, srv.URL+"/probe")
	send(t, conn, fmt.Sprintf(`["2","2","lv:%s","phx_join",{"session":%q,"url":%q}]`, id, session, srv.URL+"/probe"))
	return "lv:" + id
}

// joinDevtools dead-renders the probe, joins its devtools container and
// returns the devtools topic.
func joinDevtools(t *testing.T, srv *httptest.Server, conn *websocket.Conn) string {
	t.Helper()
	body := fetch(t, srv.URL+"/probe")
	id := match(t, `<div id="(phx-[^"]+)" style=`, []byte(body))
	session := match(t, `<div id="phx-[^"]+" style="[^"]*" data-phx-session="([^"]+)"`, []byte(body))
	send(t, conn, fmt.Sprintf(`["1","1","lv:%s","phx_join",{"session":%q,"url":%q}]`, id, session, srv.URL+"/probe"))
	return "lv:" + id
}

// TestDevelopmentModeSmoke checks that devtools renders before the page,
// joins beside it, and shows the page's warning.
func TestDevelopmentModeSmoke(t *testing.T) {
	srv := devServer(t, true, devtool.Enable())
	body := fetch(t, srv.URL+"/probe")
	devtools, main := strings.Index(body, `id="live-templ-devtools"`), strings.Index(body, "data-phx-main")
	if devtools < 0 || main < devtools || strings.Count(body, "data-phx-main") != 1 {
		t.Fatalf("the dead render has no devtools before the page: %s", body)
	}
	conn := dial(t, srv)
	devTopic := joinDevtools(t, srv, conn)
	if f := next(t, conn, devTopic); f.Event != "phx_reply" || !strings.Contains(string(f.Payload), `"status":"ok"`) ||
		!strings.Contains(string(f.Payload), "live-templ-devtools") {
		t.Fatalf("the devtools join answered %s %s", f.Event, f.Payload)
	}
	topic := joinProbe(t, srv, conn)
	if f := next(t, conn, topic); f.Event != "phx_reply" || !strings.Contains(string(f.Payload), `"status":"ok"`) {
		t.Fatalf("the page join answered %s %s", f.Event, f.Payload)
	}
	if f := next(t, conn, devTopic); f.Event != "diff" || !strings.Contains(string(f.Payload), "mounted") {
		t.Fatalf("devtools got %s %s, want a diff with the mount's warning", f.Event, f.Payload)
	}
}

// TestNoDevtoolsWithoutDevelopmentMode checks that a page renders alone
// without development mode.
func TestNoDevtoolsWithoutDevelopmentMode(t *testing.T) {
	srv := devServer(t, true)
	if body := fetch(t, srv.URL+"/probe"); strings.Contains(body, "live-templ-devtools") || strings.Count(body, "data-phx-session") != 1 {
		t.Fatalf("a page without development mode rendered devtools: %s", body)
	}
}

// TestJoinCrashRepliesJoinCrashed checks that a crashed join makes the client reload.
func TestJoinCrashRepliesJoinCrashed(t *testing.T) {
	t.Skip(`HOLE(5): reply "join crashed" to a crash during the join`)
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/probe", fixtures.DevProbePage, func(lv live.Ctx) (*fixtures.DevProbe, error) {
		if lv.Connected() {
			return nil, errors.New("no database")
		}
		return fixtures.NewDevProbe(), nil
	}))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()
	conn := dial(t, srv)
	topic := joinProbe(t, srv, conn)
	f := next(t, conn, topic)
	if want := `{"status":"error","response":{"reason":"join crashed"}}`; f.Event != "phx_reply" || string(f.Payload) != want {
		t.Fatalf("a crashed join answered %s %s, want phx_reply %s", f.Event, f.Payload, want)
	}
}
