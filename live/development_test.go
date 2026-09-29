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

// click sends the probe's event.
func click(t *testing.T, conn *websocket.Conn, topic, event string) {
	t.Helper()
	send(t, conn, fmt.Sprintf(`["2","3",%q,"event",{"type":"click","event":%q,"value":{}}]`, topic, event))
}

// TestDevelopmentModeSmoke runs a warning from mount to the development
// channel.
func TestDevelopmentModeSmoke(t *testing.T) {
	srv := devServer(t, true, live.WithDevelopment())
	res, err := http.Get(srv.URL + "/probe")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("the dead render answered %d", res.StatusCode)
	}
	conn := dial(t, srv)
	send(t, conn, `["1","1","live-templ:dev","phx_join",{}]`)
	if f := next(t, conn, "live-templ:dev"); f.Event != "phx_reply" {
		t.Fatalf("the development join answered %s", f.Event)
	}
	topic := joinProbe(t, srv, conn)
	if f := next(t, conn, topic); f.Event != "phx_reply" {
		t.Fatalf("the page join answered %s", f.Event)
	}
	if f := next(t, conn, "live-templ:dev"); f.Event != "warnings" {
		t.Fatalf("the development channel got %s, want warnings", f.Event)
	}
}

// TestDevelopmentChannelJoins checks the overlay's join with and without development mode.
func TestDevelopmentChannelJoins(t *testing.T) {
	t.Skip(`HOLE(1): reply "unmatched topic" without development mode, and spawn nothing`)
	for _, c := range []struct {
		name string
		opts []live.AppOption
		want string
	}{
		{"development", []live.AppOption{live.WithDevelopment()}, `{"status":"ok","response":{}}`},
		{"production", nil, `{"status":"error","response":{"reason":"unmatched topic"}}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			conn := dial(t, devServer(t, false, c.opts...))
			send(t, conn, `["1","1","live-templ:dev","phx_join",{}]`)
			if f := next(t, conn, "live-templ:dev"); string(f.Payload) != c.want {
				t.Fatalf("the join answered %s, want %s", f.Payload, c.want)
			}
		})
	}
}

// TestDevelopmentChannelAnswersAnEvent checks that the overlay's client events
// reach the development process.
func TestDevelopmentChannelAnswersAnEvent(t *testing.T) {
	t.Skip("HOLE(1): answer with an ok reply")
	conn := dial(t, devServer(t, false, live.WithDevelopment()))
	send(t, conn, `["1","1","live-templ:dev","phx_join",{}]`)
	next(t, conn, "live-templ:dev")
	send(t, conn, `["1","2","live-templ:dev","event",{"type":"click","event":"Overlay:Clear","value":{}}]`)
	f := next(t, conn, "live-templ:dev")
	if want := `{"status":"ok","response":{}}`; f.Event != "phx_reply" || f.Ref != "2" || string(f.Payload) != want {
		t.Fatalf("the event answered %s to ref %q with %s, want phx_reply to ref 2 with %s", f.Event, f.Ref, f.Payload, want)
	}
}

// TestDevelopmentChannelPushesWarnings checks that the warnings of a mount and of a handler reach the overlay.
func TestDevelopmentChannelPushesWarnings(t *testing.T) {
	t.Skip("HOLE(1): write the payload as JSON")
	srv := devServer(t, true, live.WithDevelopment())
	conn := dial(t, srv)
	send(t, conn, `["1","1","live-templ:dev","phx_join",{}]`)
	next(t, conn, "live-templ:dev")
	topic := joinProbe(t, srv, conn)
	next(t, conn, topic)
	var mounted struct {
		Topic    string `json:"topic"`
		Warnings []struct {
			Message string `json:"message"`
		} `json:"warnings"`
	}
	f := next(t, conn, "live-templ:dev")
	if err := json.Unmarshal(f.Payload, &mounted); err != nil {
		t.Fatal(err)
	}
	if f.Event != "warnings" || mounted.Topic != topic || len(mounted.Warnings) != 1 || mounted.Warnings[0].Message != "mounted" {
		t.Fatalf("the mount's warning pushed %s %s", f.Event, f.Payload)
	}
	click(t, conn, topic, "DevProbe:Warn")
	f = next(t, conn, "live-templ:dev")
	if !strings.Contains(string(f.Payload), `"message":"low stock","attrs":[["left","2"]]`) {
		t.Fatalf("the handler's warning pushed %s", f.Payload)
	}
}

// TestJoinCrashRepliesJoinCrashed checks that a crashed join makes the client reload.
func TestJoinCrashRepliesJoinCrashed(t *testing.T) {
	t.Skip(`HOLE(2): reply "join crashed" to a crash during the join`)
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

// TestDevelopmentChannelPushesCrash checks that a monitor delivers the crash report to the overlay.
func TestDevelopmentChannelPushesCrash(t *testing.T) {
	t.Skip("HOLE(2): push the crash report of a crashed page process")
	srv := devServer(t, false, live.WithDevelopment())
	conn := dial(t, srv)
	send(t, conn, `["1","1","live-templ:dev","phx_join",{}]`)
	next(t, conn, "live-templ:dev")
	topic := joinProbe(t, srv, conn)
	next(t, conn, topic)
	click(t, conn, topic, "DevProbe:Boom")
	if f := next(t, conn, topic); f.Event != "phx_error" {
		t.Fatalf("the crash answered %s, want phx_error", f.Event)
	}
	var crash struct {
		Topic  string `json:"topic"`
		Report struct {
			Phase   string `json:"phase"`
			Event   string `json:"event"`
			Message string `json:"message"`
			State   string `json:"state"`
			Frames  []struct {
				File    string `json:"file"`
				Library bool   `json:"library"`
			} `json:"frames"`
		} `json:"report"`
	}
	f := next(t, conn, "live-templ:dev")
	if err := json.Unmarshal(f.Payload, &crash); err != nil {
		t.Fatal(err)
	}
	r := crash.Report
	if f.Event != "crash" || crash.Topic != topic || r.Phase != "event" || r.Event != "DevProbe:Boom" ||
		!strings.Contains(r.Message, "boom") || !strings.Contains(r.State, "Left:2") {
		t.Fatalf("the crash pushed %s %s", f.Event, f.Payload)
	}
	var app bool
	for _, fr := range r.Frames {
		app = app || (!fr.Library && strings.HasSuffix(fr.File, "fixtures.go"))
	}
	if !app {
		t.Fatalf("no app frame in the probe's file: %+v", r.Frames)
	}
}
