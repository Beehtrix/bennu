// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package bennu_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/gorilla/websocket"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/devtool"
	"github.com/bilus/bennu/internal/fixtures"
	"github.com/bilus/bennu/internal/tree"
	"github.com/bilus/bennu/internal/wire"
)

// devServer serves /probe with optional mount warnings and application options.
func devServer(t *testing.T, warn bool, opts ...bennu.AppOption) *httptest.Server {
	t.Helper()
	app := bennu.NewApp(opts...)
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/probe", fixtures.DevProbePage, func(lv bennu.Ctx) (*fixtures.DevProbe, error) {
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

// fetch GETs url and returns its body, failing the test on a non-200 response.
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

// dial connects to the test server's live WebSocket endpoint.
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

// send writes a JSON frame as a WebSocket text message.
func send(t *testing.T, conn *websocket.Conn, frame string) {
	t.Helper()
	if err := conn.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
		t.Fatal(err)
	}
}

// next waits up to two seconds for a frame on topic, skipping other topics.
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

// joinProbe fetches the probe page, sends its join and returns its topic.
func joinProbe(t *testing.T, srv *httptest.Server, conn *websocket.Conn) string {
	t.Helper()
	id, session := deadRender(t, srv.URL+"/probe")
	send(t, conn, fmt.Sprintf(`["2","2","lv:%s","phx_join",{"session":%q,"url":%q}]`, id, session, srv.URL+"/probe"))
	return "lv:" + id
}

// click sends a click event to the probe's topic.
func click(t *testing.T, conn *websocket.Conn, topic, event string) {
	t.Helper()
	send(t, conn, fmt.Sprintf(`["2","3",%q,"event",{"type":"click","event":%q,"value":{}}]`, topic, event))
}

// joinDevtools joins the devtools container in the probe page's body with
// its session token and returns the container's topic.
func joinDevtools(t *testing.T, srv *httptest.Server, conn *websocket.Conn, body string) string {
	t.Helper()
	id := match(t, `<div id="(phx-[^"]+)" style=`, []byte(body))
	session := match(t, `<div id="phx-[^"]+" style="[^"]*" data-phx-session="([^"]+)"`, []byte(body))
	send(t, conn, fmt.Sprintf(`["1","1","lv:%s","phx_join",{"session":%q,"url":%q}]`, id, session, srv.URL+"/probe"))
	return "lv:" + id
}

// TestDevelopmentModeSmoke checks devtools placement, independent joins
// and delivery of a mount warning as a diff.
func TestDevelopmentModeSmoke(t *testing.T) {
	srv := devServer(t, true, devtool.Enable())
	body := fetch(t, srv.URL+"/probe")
	devtools, main := strings.Index(body, `id="bennu-devtools"`), strings.Index(body, "data-phx-main")
	if devtools < 0 || main < devtools || strings.Count(body, "data-phx-main") != 1 {
		t.Fatalf("the dead render has no devtools before the page: %s", body)
	}
	conn := dial(t, srv)
	devTopic := joinDevtools(t, srv, conn, body)
	if f := next(t, conn, devTopic); f.Event != "phx_reply" || !strings.Contains(string(f.Payload), `"status":"ok"`) ||
		!strings.Contains(string(f.Payload), "bennu-devtools") {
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

// TestNoDevtoolsWithoutDevelopmentMode checks that the default application
// renders a single page container without devtools.
func TestNoDevtoolsWithoutDevelopmentMode(t *testing.T) {
	srv := devServer(t, true)
	if body := fetch(t, srv.URL+"/probe"); strings.Contains(body, "bennu-devtools") || strings.Count(body, "data-phx-session") != 1 {
		t.Fatalf("a page without development mode rendered devtools: %s", body)
	}
}

// TestDevtoolsShowsACrash checks that a handler panic produces an ok reply
// for the page, so the client keeps it, and a crash report diff for devtools.
func TestDevtoolsShowsACrash(t *testing.T) {
	srv := devServer(t, false, devtool.Enable())
	conn := dial(t, srv)
	devTopic := joinDevtools(t, srv, conn, fetch(t, srv.URL+"/probe"))
	next(t, conn, devTopic)
	topic := joinProbe(t, srv, conn)
	next(t, conn, topic)
	click(t, conn, topic, "Boom")
	if f := next(t, conn, topic); f.Event != "phx_reply" || !strings.Contains(string(f.Payload), `"status":"ok"`) {
		t.Fatalf("the crash answered %s %s, want an ok reply", f.Event, f.Payload)
	}
	f := next(t, conn, devTopic)
	if p := string(f.Payload); f.Event != "diff" || !strings.Contains(p, "panic: boom") ||
		!strings.Contains(p, "Boom") || !strings.Contains(p, "fixtures.go") {
		t.Fatalf("devtools got %s %s, want a diff with the crash report", f.Event, f.Payload)
	}
	// A panic's frames have no column.
	if at := regexp.MustCompile(`fixtures\.go:\d+:\d`).FindString(string(f.Payload)); at != "" {
		t.Fatalf("devtools shows the frame %s, want a line without a column", at)
	}
}

// TestDevtoolsJoinKeepsADeadRenderCrash requires the join reply to contain
// the dead render's crash text from devtools' session.
func TestDevtoolsJoinKeepsADeadRenderCrash(t *testing.T) {
	srv := failingServer(t, true, devtool.Enable())
	_, body := get(t, srv.URL+"/probe")
	conn := dial(t, srv)
	devTopic := joinDevtools(t, srv, conn, body)
	if f := next(t, conn, devTopic); f.Event != "phx_reply" || !strings.Contains(string(f.Payload), "panic: boom") {
		t.Fatalf("the devtools join answered %s %s, want the dead render's crash", f.Event, f.Payload)
	}
}

// TestJoinCrashRepliesJoinCrashed checks the error reply for a failed connected mount.
func TestJoinCrashRepliesJoinCrashed(t *testing.T) {
	app := bennu.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/probe", fixtures.DevProbePage, func(lv bennu.Ctx) (*fixtures.DevProbe, error) {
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

// TestDevtoolsShowsAJoinCrash checks that in development mode a page's
// failed join gets an empty page and devtools gets the crash.
func TestDevtoolsShowsAJoinCrash(t *testing.T) {
	app := bennu.NewApp(devtool.Enable())
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/probe", fixtures.DevProbePage, func(lv bennu.Ctx) (*fixtures.DevProbe, error) {
		if lv.Connected() {
			return nil, errors.New("no database")
		}
		return fixtures.NewDevProbe(), nil
	}))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	conn := dial(t, srv)
	devTopic := joinDevtools(t, srv, conn, fetch(t, srv.URL+"/probe"))
	next(t, conn, devTopic)
	topic := joinProbe(t, srv, conn)
	f := next(t, conn, topic)
	if want := `{"status":"ok","response":{"rendered":{"s":[""]},"liveview_version":"1.2.8"}}`; f.Event != "phx_reply" || string(f.Payload) != want {
		t.Fatalf("the crashed join answered %s %s, want phx_reply %s", f.Event, f.Payload, want)
	}
	if f := next(t, conn, devTopic); f.Event != "diff" || !strings.Contains(string(f.Payload), "mount: no database") {
		t.Fatalf("devtools got %s %s, want a diff with the join's crash", f.Event, f.Payload)
	}
}

// TestDevtoolsShowsThePlaceOfAValuesError checks that devtools lists the
// place of a templ.Error from a failed render, with its column.
func TestDevtoolsShowsThePlaceOfAValuesError(t *testing.T) {
	app := bennu.NewApp(devtool.Enable())
	mux := http.NewServeMux()
	page := func(lv bennu.Ctx, p *fixtures.DevProbe) (*tree.Tree, error) {
		if lv.Connected() {
			return nil, templ.Error{Err: errors.New("no title"), FileName: "page.templ", Line: 6, Col: 29}
		}
		return fixtures.DevProbePage(lv, p)
	}
	mux.Handle(app.Handler("/probe", page, func(lv bennu.Ctx) (*fixtures.DevProbe, error) {
		return fixtures.NewDevProbe(), nil
	}))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	conn := dial(t, srv)
	devTopic := joinDevtools(t, srv, conn, fetch(t, srv.URL+"/probe"))
	next(t, conn, devTopic)
	joinProbe(t, srv, conn)
	f := next(t, conn, devTopic)
	if p := string(f.Payload); f.Event != "diff" || !strings.Contains(p, "no title") || !strings.Contains(p, "page.templ:6:29") {
		t.Fatalf("devtools got %s %s, want a diff with the error and page.templ:6:29", f.Event, f.Payload)
	}
}

// TestDevtoolsShowsAnInvalidEvent requires a page crash for an undecodable
// form value and a devtools diff identifying the error and client event phase.
func TestDevtoolsShowsAnInvalidEvent(t *testing.T) {
	srv := devServer(t, false, devtool.Enable())
	conn := dial(t, srv)
	devTopic := joinDevtools(t, srv, conn, fetch(t, srv.URL+"/probe"))
	next(t, conn, devTopic)
	topic := joinProbe(t, srv, conn)
	next(t, conn, topic)
	send(t, conn, fmt.Sprintf(`["2","3",%q,"event",{"type":"form","event":"Warn","value":"%%zz"}]`, topic))
	if f := next(t, conn, topic); f.Event != "phx_reply" || !strings.Contains(string(f.Payload), `"status":"ok"`) {
		t.Fatalf("the invalid event answered %s %s, want an ok reply", f.Event, f.Payload)
	}
	f := next(t, conn, devTopic)
	if p := string(f.Payload); f.Event != "diff" || !strings.Contains(p, "event form value") || !strings.Contains(p, "client event") {
		t.Fatalf("devtools got %s %s, want a diff with the decoding error", f.Event, f.Payload)
	}
}

// TestDevtoolsJoinCrashStaysAnError checks that devtools' own failed join
// still gets the error reply, so the client rejoins it.
func TestDevtoolsJoinCrashStaysAnError(t *testing.T) {
	app := bennu.NewApp(bennu.WithDevTools(fixtures.DevProbePage, func(lv bennu.Ctx) (*fixtures.DevProbe, error) {
		if lv.Connected() {
			return nil, errors.New("devtools down")
		}
		return fixtures.NewDevProbe(), nil
	}))
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/probe", fixtures.DevProbePage, func(bennu.Ctx) (*fixtures.DevProbe, error) {
		return fixtures.NewDevProbe(), nil
	}))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	conn := dial(t, srv)
	devTopic := joinDevtools(t, srv, conn, fetch(t, srv.URL+"/probe"))
	f := next(t, conn, devTopic)
	if want := `{"status":"error","response":{"reason":"join crashed"}}`; f.Event != "phx_reply" || string(f.Payload) != want {
		t.Fatalf("devtools' crashed join answered %s %s, want phx_reply %s", f.Event, f.Payload, want)
	}
}
