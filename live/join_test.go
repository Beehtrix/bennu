// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/gorilla/websocket"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/live/internal/fixtures"
	"github.com/bilus/live-templ/tree"
)

type greeting struct{}

func greetingPage(live.Ctx, *greeting) live.Component {
	return component.Must(component.New(func(context.Context) (*tree.Tree, error) {
		return tree.New([]string{"<h1>Hello, world!</h1>"}), nil
	}))
}

func mountGreeting(live.Ctx) (*greeting, error) { return &greeting{}, nil }

// TestJoinRepliesWithStatics checks the join sends the dead render's statics.
func TestJoinRepliesWithStatics(t *testing.T) {
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/hello", greetingPage, mountGreeting))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	id, session := deadRender(t, srv.URL+"/hello")

	conn, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+"/live/websocket?vsn=2.0.0", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	join := fmt.Sprintf(`["1","1","lv:%s","phx_join",{"session":%q,"url":%q}]`,
		id, session, srv.URL+"/hello")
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
		Status   string `json:"status"`
		Response struct {
			Rendered json.RawMessage `json:"rendered"`
		} `json:"response"`
	}
	if err := json.Unmarshal(frame[4], &reply); err != nil {
		t.Fatal(err)
	}
	if reply.Status != "ok" {
		t.Fatalf("join replied %q, want ok", reply.Status)
	}
	var rendered struct {
		Statics []string `json:"s"`
	}
	if err := json.Unmarshal(reply.Response.Rendered, &rendered); err != nil {
		t.Fatal(err)
	}
	want := []string{"<h1>Hello, world!</h1>"}
	if !slices.Equal(rendered.Statics, want) {
		t.Fatalf("statics = %q, want %q", rendered.Statics, want)
	}
}

// deadRender fetches a page and extracts its main container's ID and
// session token for a subsequent join.
func deadRender(t *testing.T, url string) (id, session string) {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return match(t, `id="(phx-[^"]+)" data-phx-main`, body), match(t, `data-phx-main data-phx-session="([^"]+)"`, body)
}

func match(t *testing.T, pattern string, body []byte) string {
	t.Helper()
	m := regexp.MustCompile(pattern).FindSubmatch(body)
	if m == nil {
		t.Fatalf("no %s in the dead render", pattern)
	}
	return string(m[1])
}

// TestMountConnectedOnJoin checks Connected is false for the dead render's
// mount and true for the join's.
func TestMountConnectedOnJoin(t *testing.T) {
	saw := make(chan bool, 2)
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/hello", greetingPage, func(lv live.Ctx) (*greeting, error) {
		saw <- lv.Connected()
		return &greeting{}, nil
	}))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	id, session := deadRender(t, srv.URL+"/hello")
	if <-saw {
		t.Fatal("the dead render mounted connected")
	}

	conn, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+"/live/websocket?vsn=2.0.0", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	join := fmt.Sprintf(`["1","1","lv:%s","phx_join",{"session":%q,"url":%q}]`,
		id, session, srv.URL+"/hello")
	if err := conn.WriteMessage(websocket.TextMessage, []byte(join)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := conn.ReadMessage(); err != nil {
		t.Fatal(err)
	}
	if !<-saw {
		t.Fatal("the join mounted disconnected")
	}
}

// TestMountPathValuesOnJoin checks the mount reads the same path value on the
// dead render and on the join.
func TestMountPathValuesOnJoin(t *testing.T) {
	saw := make(chan string, 2)
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/houses/{house}/thermostat", greetingPage, func(lv live.Ctx) (*greeting, error) {
		saw <- lv.PathValue("house")
		return &greeting{}, nil
	}))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	id, session := deadRender(t, srv.URL+"/houses/mine/thermostat")
	if got := <-saw; got != "mine" {
		t.Fatalf("the dead render mounted with house %q, want mine", got)
	}

	conn, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+"/live/websocket?vsn=2.0.0", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	join := fmt.Sprintf(`["1","1","lv:%s","phx_join",{"session":%q,"url":%q}]`,
		id, session, srv.URL+"/houses/mine/thermostat")
	if err := conn.WriteMessage(websocket.TextMessage, []byte(join)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := conn.ReadMessage(); err != nil {
		t.Fatal(err)
	}
	if got := <-saw; got != "mine" {
		t.Fatalf("the join mounted with house %q, want mine", got)
	}
}

// TestSessionReachesTheJoin checks that the session from the dead render reaches
// the mount on the join.
func TestSessionReachesTheJoin(t *testing.T) {
	saw := make(chan string, 2)
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/hello", greetingPage, func(lv live.Ctx) (*greeting, error) {
		saw <- lv.Session("user")
		return &greeting{}, nil
	}, live.WithSession(func(*http.Request) (map[string]string, error) {
		return map[string]string{"user": "101"}, nil
	})))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	id, session := deadRender(t, srv.URL+"/hello")
	if got := <-saw; got != "101" {
		t.Fatalf("the dead render mounted with user %q, want 101", got)
	}

	conn, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+"/live/websocket?vsn=2.0.0", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	join := fmt.Sprintf(`["1","1","lv:%s","phx_join",{"session":%q,"url":%q}]`,
		id, session, srv.URL+"/hello")
	if err := conn.WriteMessage(websocket.TextMessage, []byte(join)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := conn.ReadMessage(); err != nil {
		t.Fatal(err)
	}
	if got := <-saw; got != "101" {
		t.Fatalf("the join mounted with user %q, want 101", got)
	}
}

// TestForgedTokenJoinRepliesStale requires the stale reply, with no error
// details, for a join with a token signed by another server.
func TestForgedTokenJoinRepliesStale(t *testing.T) {
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/hello", greetingPage, mountGreeting))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	forger := live.NewApp()
	fmux := http.NewServeMux()
	fmux.Handle(forger.Handler("/hello", greetingPage, mountGreeting))
	fsrv := httptest.NewServer(fmux)
	defer fsrv.Close()

	id, _ := deadRender(t, srv.URL+"/hello")
	_, stolen := deadRender(t, fsrv.URL+"/hello")

	conn, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+"/live/websocket?vsn=2.0.0", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	join := fmt.Sprintf(`["1","1","lv:%s","phx_join",{"session":%q,"url":%q}]`,
		id, stolen, srv.URL+"/hello")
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
		Status   string          `json:"status"`
		Response json.RawMessage `json:"response"`
	}
	if err := json.Unmarshal(frame[4], &reply); err != nil {
		t.Fatal(err)
	}
	if reply.Status != "error" || string(reply.Response) != `{"reason":"stale"}` {
		t.Fatalf("forged join replied %s %s, want the stale reply",
			reply.Status, reply.Response)
	}
}

// TestJoinOnAnotherTopicGetsAStaleReply requires the stale reply when a
// valid token is used to join another topic: the topic must match the
// token's page.
func TestJoinOnAnotherTopicGetsAStaleReply(t *testing.T) {
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/hello", greetingPage, mountGreeting))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	_, session := deadRender(t, srv.URL+"/hello")
	conn, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+"/live/websocket?vsn=2.0.0", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	join := fmt.Sprintf(`["1","1","lv:phx-other","phx_join",{"session":%q,"url":%q}]`,
		session, srv.URL+"/hello")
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
		Status   string          `json:"status"`
		Response json.RawMessage `json:"response"`
	}
	if err := json.Unmarshal(frame[4], &reply); err != nil {
		t.Fatal(err)
	}
	if reply.Status != "error" || string(reply.Response) != `{"reason":"stale"}` {
		t.Fatalf("a join on another topic replied %s %s, want the stale reply",
			reply.Status, reply.Response)
	}
}

// TestForgedStaticTokenGetsAStaleReply requires the stale reply for a forged
// static token even with a valid session token. Both tokens need verification.
func TestForgedStaticTokenGetsAStaleReply(t *testing.T) {
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/hello", greetingPage, mountGreeting))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	id, session := deadRender(t, srv.URL+"/hello")
	conn, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+"/live/websocket?vsn=2.0.0", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	join := fmt.Sprintf(`["1","1","lv:%s","phx_join",{"session":%q,"static":"forged","url":%q}]`,
		id, session, srv.URL+"/hello")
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
		Status   string          `json:"status"`
		Response json.RawMessage `json:"response"`
	}
	if err := json.Unmarshal(frame[4], &reply); err != nil {
		t.Fatal(err)
	}
	if reply.Status != "error" || string(reply.Response) != `{"reason":"stale"}` {
		t.Fatalf("a forged static token replied %s %s, want the stale reply",
			reply.Status, reply.Response)
	}
}

// TestStaticTokenOfAnotherPageIsRejected requires the stale reply when a
// valid static token belongs to another page: the static and session
// tokens must belong to the same page.
func TestStaticTokenOfAnotherPageIsRejected(t *testing.T) {
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/hello", greetingPage, mountGreeting))
	mux.Handle(app.Handler("/other", greetingPage, mountGreeting))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	id, session := deadRender(t, srv.URL+"/hello")
	static := staticOf(t, srv.URL+"/other")
	conn, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+"/live/websocket?vsn=2.0.0", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	join := fmt.Sprintf(`["1","1","lv:%s","phx_join",{"session":%q,"static":%q,"url":%q}]`,
		id, session, static, srv.URL+"/hello")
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
		Status   string          `json:"status"`
		Response json.RawMessage `json:"response"`
	}
	if err := json.Unmarshal(frame[4], &reply); err != nil {
		t.Fatal(err)
	}
	if reply.Status != "error" || string(reply.Response) != `{"reason":"stale"}` {
		t.Fatalf("another page's static token replied %s %s, want the stale reply",
			reply.Status, reply.Response)
	}
}

// staticOf dead-renders url and returns its container's static token.
func staticOf(t *testing.T, url string) string {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`data-phx-static="([^"]*)"`).FindSubmatch(body)
	if m == nil {
		t.Fatalf("no static token in %s", body)
	}
	return string(m[1])
}

// TestJoinURLMismatchCrashes checks that a URL mismatch rejects the join
// with a "join crashed" reply. A view cannot mount at a client URL that
// differs from the URL in its signed token.
func TestJoinURLMismatchCrashes(t *testing.T) {
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/hello", greetingPage, mountGreeting))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	id, session := deadRender(t, srv.URL+"/hello")
	conn, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+"/live/websocket?vsn=2.0.0", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	join := fmt.Sprintf(`["1","1","lv:%s","phx_join",{"session":%q,"url":%q}]`,
		id, session, srv.URL+"/other")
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
	if want := `{"status":"error","response":{"reason":"join crashed"}}`; string(frame[3]) != `"phx_reply"` || string(frame[4]) != want {
		t.Fatalf("a join from another URL answered %s %s, want phx_reply %s", frame[3], frame[4], want)
	}
}

// probeJoined dead-renders path, joins it over a socket, and returns the
// connection and the page id, ready for an event.
func probeJoined(t *testing.T, srv *httptest.Server, path string) (*websocket.Conn, string) {
	t.Helper()
	id, session := deadRender(t, srv.URL+path)
	conn, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+"/live/websocket?vsn=2.0.0", nil)
	if err != nil {
		t.Fatal(err)
	}
	join := fmt.Sprintf(`["1","1","lv:%s","phx_join",{"session":%q,"url":%q}]`,
		id, session, srv.URL+path)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(join)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := conn.ReadMessage(); err != nil {
		t.Fatal(err)
	}
	return conn, id
}

// replyEvent is the event name of the next frame the connection reads.
func replyEvent(t *testing.T, conn *websocket.Conn) string {
	t.Helper()
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	var frame [5]json.RawMessage
	if err := json.Unmarshal(data, &frame); err != nil {
		t.Fatal(err)
	}
	return string(frame[3])
}

// TestHandlerReceivesTheCtx checks the handler gets the process's =lv=: the
// route has a wildcard, and the handler reads it.
func TestHandlerReceivesTheCtx(t *testing.T) {
	saw := make(chan string, 1)
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/houses/{house}/probe", fixtures.ProbePage, func(live.Ctx) (*fixtures.CtxProbe, error) {
		return fixtures.NewCtxProbe(saw), nil
	}))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	conn, id := probeJoined(t, srv, "/houses/mine/probe")
	defer conn.Close()
	event := fmt.Sprintf(`["1","2","lv:%s","event",{"type":"click","event":"CtxProbe:Right","value":{}}]`, id)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(event)); err != nil {
		t.Fatal(err)
	}
	if got := replyEvent(t, conn); got != `"phx_reply"` {
		t.Fatalf("the event answered %s, want phx_reply", got)
	}
	if got := <-saw; got != "mine" {
		t.Fatalf("the handler saw house %q, want mine", got)
	}
}

// TestUnlistedHandlerCrashes checks a name the table lacks crashes the process
// instead of running anything.
func TestUnlistedHandlerCrashes(t *testing.T) {
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/probe", fixtures.ProbePage, func(live.Ctx) (*fixtures.CtxProbe, error) {
		return fixtures.NewCtxProbe(make(chan string, 1)), nil
	}))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	conn, id := probeJoined(t, srv, "/probe")
	defer conn.Close()
	event := fmt.Sprintf(`["1","2","lv:%s","event",{"type":"click","event":"Unlisted","value":{}}]`, id)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(event)); err != nil {
		t.Fatal(err)
	}
	if got := replyEvent(t, conn); got != `"phx_error"` {
		t.Fatalf("an unlisted name answered %s, want phx_error", got)
	}
}

// TestHandlerReceivesItsParameters verifies the value an event carries reaches the
// handler as its parameter, and is converted to the parameter's type.
func TestHandlerReceivesItsParameters(t *testing.T) {
	set := make(chan int, 1)
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/set", fixtures.SetterPage, func(live.Ctx) (*fixtures.Setter, error) {
		return fixtures.NewSetter(set), nil
	}))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	conn, id := probeJoined(t, srv, "/set")
	defer conn.Close()
	event := fmt.Sprintf(`["1","2","lv:%s","event",{"type":"click","event":"Setter:Set","value":{"n":"7"}}]`, id)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(event)); err != nil {
		t.Fatal(err)
	}
	if got := replyEvent(t, conn); got != `"phx_reply"` {
		t.Fatalf("the event answered %s, want phx_reply", got)
	}
	if got := <-set; got != 7 {
		t.Fatalf("the handler received %d, want 7", got)
	}
}

// TestAJSONNumberReachesTheHandlerAsText checks a value a JavaScript hook pushes
// as a number reaches the handler: the client sends attribute values as strings,
// and the translation keeps a number's JSON text.
func TestAJSONNumberReachesTheHandlerAsText(t *testing.T) {
	set := make(chan int, 1)
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/set", fixtures.SetterPage, func(live.Ctx) (*fixtures.Setter, error) {
		return fixtures.NewSetter(set), nil
	}))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	conn, id := probeJoined(t, srv, "/set")
	defer conn.Close()
	event := fmt.Sprintf(`["1","2","lv:%s","event",{"type":"click","event":"Setter:Set","value":{"n":7}}]`, id)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(event)); err != nil {
		t.Fatal(err)
	}
	if got := replyEvent(t, conn); got != `"phx_reply"` {
		t.Fatalf("the event answered %s, want phx_reply", got)
	}
	if got := <-set; got != 7 {
		t.Fatalf("the handler received %d, want 7", got)
	}
}

// TestAValueThatDoesNotBindCrashes checks a value that does not read as the
// parameter's type crashes the process, like any other handler error.
func TestAValueThatDoesNotBindCrashes(t *testing.T) {
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/set", fixtures.SetterPage, func(live.Ctx) (*fixtures.Setter, error) {
		return fixtures.NewSetter(make(chan int, 1)), nil
	}))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	conn, id := probeJoined(t, srv, "/set")
	defer conn.Close()
	event := fmt.Sprintf(`["1","2","lv:%s","event",{"type":"click","event":"Setter:Set","value":{"n":"seven"}}]`, id)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(event)); err != nil {
		t.Fatal(err)
	}
	if got := replyEvent(t, conn); got != `"phx_error"` {
		t.Fatalf("a value that does not bind answered %s, want phx_error", got)
	}
}

// pinger is a nested component's state, with one handler that records
// the id it ran under.
type pinger struct{ ran chan string }

func (p *pinger) Ping(lv live.Ctx) { p.ran <- lv.ID().String() }

func (p *pinger) DispatchTable() live.DispatchTable {
	return live.DispatchTable{"pinger:Ping": func(lv live.Ctx, _ live.Event) error {
		p.Ping(lv)
		return nil
	}}
}

// pingBoard is a page state with two nested components, and the
// DispatchTarget method livegen would write for it, with an empty loop.
type pingBoard struct{ Left, Right pinger }

func (b *pingBoard) DispatchTarget(id string) (any, bool) {
	switch id {
	case "Left":
		return &b.Left, true
	case "Right":
		return &b.Right, true
	}
	if component.RowKeys(id, "Rows") != nil {
		return nil, true
	}
	return nil, false
}

func pingBoardPage(live.Ctx, *pingBoard) live.Component {
	return component.Must(component.New(func(context.Context) (*tree.Tree, error) {
		return tree.New([]string{"<p>board</p>"}), nil
	}))
}

// TestEventReachesANestedComponent checks that =Right/pinger:Ping= runs a handler under
// an =lv= whose id is =Right=, and that the event gets =phx_reply=. Without it the
// walk could run the handler under the page's =lv=, whose id is empty, and the
// handler would not have the id of its own component.
func TestEventReachesANestedComponent(t *testing.T) {
	ran := make(chan string, 1)
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/board", pingBoardPage, func(live.Ctx) (*pingBoard, error) {
		return &pingBoard{Left: pinger{ran: ran}, Right: pinger{ran: ran}}, nil
	}))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	conn, id := probeJoined(t, srv, "/board")
	defer conn.Close()
	event := fmt.Sprintf(`["1","2","lv:%s","event",{"type":"click","event":"Right/pinger:Ping","value":{}}]`, id)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(event)); err != nil {
		t.Fatal(err)
	}
	if got := replyEvent(t, conn); got != `"phx_reply"` {
		t.Fatalf("the event answered %s, want phx_reply", got)
	}
	if got := <-ran; got != "Right" {
		t.Fatalf("the handler ran under id %q, want Right", got)
	}
}

// TestAnIDNamingNoComponentCrashes checks that =Middle/pinger:Ping= gets =phx_error=,
// like a name missing from the table, so the client rejoins the page. Without
// it the walk could ignore a wrong id, against the rule of the event handling
// chapter that an unhandled name crashes the process.
func TestAnIDNamingNoComponentCrashes(t *testing.T) {
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/board", pingBoardPage, func(live.Ctx) (*pingBoard, error) {
		return &pingBoard{}, nil
	}))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	conn, id := probeJoined(t, srv, "/board")
	defer conn.Close()
	event := fmt.Sprintf(`["1","2","lv:%s","event",{"type":"click","event":"Middle/pinger:Ping","value":{}}]`, id)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(event)); err != nil {
		t.Fatal(err)
	}
	if got := replyEvent(t, conn); got != `"phx_error"` {
		t.Fatalf("an id naming no component answered %s, want phx_error", got)
	}
}

// TestAnEventForARowThatIsGoneIsANoOp checks that =Rows[9]/pinger:Ping= gets
// =phx_reply= and runs no handler, since the row left the collection.
func TestAnEventForARowThatIsGoneIsANoOp(t *testing.T) {
	ran := make(chan string, 1)
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/board", pingBoardPage, func(live.Ctx) (*pingBoard, error) {
		return &pingBoard{Left: pinger{ran: ran}, Right: pinger{ran: ran}}, nil
	}))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	conn, id := probeJoined(t, srv, "/board")
	defer conn.Close()
	event := fmt.Sprintf(`["1","2","lv:%s","event",{"type":"click","event":"Rows[9]/pinger:Ping","value":{}}]`, id)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(event)); err != nil {
		t.Fatal(err)
	}
	if got := replyEvent(t, conn); got != `"phx_reply"` {
		t.Fatalf("an event for a row that is gone answered %s, want phx_reply", got)
	}
	select {
	case got := <-ran:
		t.Fatalf("a handler ran under id %q for a row that is gone", got)
	default:
	}
}

// recordingBoard holds two pingers recorded during render, without a DispatchTarget method.
type recordingBoard struct{ Left, Right pinger }

func recordingBoardPage(lv live.Ctx, b *recordingBoard) live.Component {
	return component.Must(component.New(func(context.Context) (*tree.Tree, error) {
		lv.WithID("Left").Target(&b.Left)
		lv.WithID("Right").Target(&b.Right)
		return tree.New([]string{"<p>board</p>"}), nil
	}))
}

// TestARecordedComponentNeedsNoWalk checks that Right/pinger:Ping runs under id Right without DispatchTarget.
func TestARecordedComponentNeedsNoWalk(t *testing.T) {
	ran := make(chan string, 1)
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/board", recordingBoardPage, func(live.Ctx) (*recordingBoard, error) {
		return &recordingBoard{Left: pinger{ran: ran}, Right: pinger{ran: ran}}, nil
	}))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	conn, id := probeJoined(t, srv, "/board")
	defer conn.Close()
	event := fmt.Sprintf(`["1","2","lv:%s","event",{"type":"click","event":"Right/pinger:Ping","value":{}}]`, id)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(event)); err != nil {
		t.Fatal(err)
	}
	if got := replyEvent(t, conn); got != `"phx_reply"` {
		t.Fatalf("the event answered %s, want phx_reply", got)
	}
	if got := <-ran; got != "Right" {
		t.Fatalf("the handler ran under id %q, want Right", got)
	}
}

// TestEventRunsTheHandler checks a click frame runs the named handler and gets
// the diff produced by that change.
func TestEventRunsTheHandler(t *testing.T) {
	clicked := make(chan string, 1)
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/click", fixtures.ClickerPage, func(live.Ctx) (*fixtures.Clicker, error) {
		return fixtures.NewClicker(clicked), nil
	}))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	id, session := deadRender(t, srv.URL+"/click")
	conn, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+"/live/websocket?vsn=2.0.0", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	join := fmt.Sprintf(`["1","1","lv:%s","phx_join",{"session":%q,"url":%q}]`,
		id, session, srv.URL+"/click")
	if err := conn.WriteMessage(websocket.TextMessage, []byte(join)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := conn.ReadMessage(); err != nil {
		t.Fatal(err)
	}

	event := fmt.Sprintf(`["1","2","lv:%s","event",{"type":"click","event":"Clicker:Ping","value":{}}]`, id)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(event)); err != nil {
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
		Status   string          `json:"status"`
		Response json.RawMessage `json:"response"`
	}
	if err := json.Unmarshal(frame[4], &reply); err != nil {
		t.Fatal(err)
	}
	if want := `{"diff":{"1":"1"}}`; reply.Status != "ok" || string(reply.Response) != want {
		t.Fatalf("event replied %s %s, want ok with %s",
			reply.Status, reply.Response, want)
	}
	select {
	case <-clicked:
	default:
		t.Fatal("the reply arrived but the handler did not run")
	}
}

// TestUnknownEventCrashesTheProcess checks an event with no handler pushes
// phx_error, so the client rejoins.
func TestUnknownEventCrashesTheProcess(t *testing.T) {
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/hello", greetingPage, mountGreeting))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	id, session := deadRender(t, srv.URL+"/hello")
	conn, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+"/live/websocket?vsn=2.0.0", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	join := fmt.Sprintf(`["1","1","lv:%s","phx_join",{"session":%q,"url":%q}]`,
		id, session, srv.URL+"/hello")
	if err := conn.WriteMessage(websocket.TextMessage, []byte(join)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := conn.ReadMessage(); err != nil {
		t.Fatal(err)
	}

	event := fmt.Sprintf(`["1","2","lv:%s","event",{"type":"click","event":"Nope","value":{}}]`, id)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(event)); err != nil {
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
	if string(frame[3]) != `"phx_error"` {
		t.Fatalf("unknown event answered %s, want phx_error", frame[3])
	}
}

// TestMetaOverridesTheQueryString checks that =meta='s value replaces the query
// string's value for a shared key.
func TestMetaOverridesTheQueryString(t *testing.T) {
	set := make(chan int, 1)
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/set", fixtures.SetterPage, func(live.Ctx) (*fixtures.Setter, error) {
		return fixtures.NewSetter(set), nil
	}))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	conn, id := probeJoined(t, srv, "/set")
	defer conn.Close()
	event := fmt.Sprintf(`["1","2","lv:%s","event",{"type":"form","event":"Setter:Set","value":"n=3","meta":{"n":"7","_target":"n"}}]`, id)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(event)); err != nil {
		t.Fatal(err)
	}
	if got := replyEvent(t, conn); got != `"phx_reply"` {
		t.Fatalf("the event answered %s, want phx_reply", got)
	}
	if got := <-set; got != 7 {
		t.Fatalf("the handler received %d, want 7", got)
	}
}

// styled is a page state with one CSS component on two elements.
type styled struct{ Pings int }

func (s *styled) DispatchTable() live.DispatchTable {
	return live.DispatchTable{"styled:Ping": func(live.Ctx, live.Event) error {
		s.Pings++
		return nil
	}}
}

// card is a CSS component, as a css block builds one.
var card = templ.ComponentCSSClass{ID: "card", Class: ".card{color:red}"}

func styledPage(lv live.Ctx, s *styled) live.Component {
	return component.Must(component.New(func(context.Context) (*tree.Tree, error) {
		t := tree.New([]string{"", `<b class="card">`, "</b>", `<i class="card">x</i>`})
		t.Set(0, live.CSS(lv, card))
		t.Set(1, tree.Text(s.Pings))
		t.Set(2, live.CSS(lv, card))
		return t, nil
	}))
}

// TestEveryRenderWritesAStyleOnce checks the fresh context on a page written by
// hand, with one CSS component on two elements. The join writes the style in
// front of the first element alone, and a click's render leaves both style
// slots out of the diff.
func TestEveryRenderWritesAStyleOnce(t *testing.T) {
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/styled", styledPage, func(live.Ctx) (*styled, error) {
		return &styled{}, nil
	}))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	id, session := deadRender(t, srv.URL+"/styled")
	conn, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+"/live/websocket?vsn=2.0.0", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	join := fmt.Sprintf(`["1","1","lv:%s","phx_join",{"session":%q,"url":%q}]`,
		id, session, srv.URL+"/styled")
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
	var joined struct {
		Response struct {
			Rendered map[string]json.RawMessage `json:"rendered"`
		} `json:"response"`
	}
	if err := json.Unmarshal(frame[4], &joined); err != nil {
		t.Fatal(err)
	}
	style := `"\u003cstyle type=\"text/css\"\u003e.card{color:red}\u003c/style\u003e"`
	if got := string(joined.Response.Rendered["0"]); got != style {
		t.Fatalf("the first use renders %s, want %s", got, style)
	}
	if got := string(joined.Response.Rendered["2"]); got != `""` {
		t.Fatalf("the second use renders %s, want nothing", got)
	}

	event := fmt.Sprintf(`["1","2","lv:%s","event",{"type":"click","event":"styled:Ping","value":{}}]`, id)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(event)); err != nil {
		t.Fatal(err)
	}
	if _, data, err = conn.ReadMessage(); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &frame); err != nil {
		t.Fatal(err)
	}
	var reply struct {
		Status   string          `json:"status"`
		Response json.RawMessage `json:"response"`
	}
	if err := json.Unmarshal(frame[4], &reply); err != nil {
		t.Fatal(err)
	}
	if want := `{"diff":{"1":"1"}}`; reply.Status != "ok" || string(reply.Response) != want {
		t.Fatalf("the click replied %s %s, want ok with %s", reply.Status, reply.Response, want)
	}
}

// inlinedBoard is a page state whose table holds an entry for a nested
// component under the prefixed name, as livegen inlines it, and no
// DispatchTarget.
type inlinedBoard struct{ Right pinger }

func (b *inlinedBoard) DispatchTable() live.DispatchTable {
	return live.DispatchTable{"Right/pinger:Ping": func(lv live.Ctx, _ live.Event) error {
		p := &b.Right
		p.Ping(lv.WithID("Right"))
		return nil
	}}
}

func inlinedBoardPage(live.Ctx, *inlinedBoard) live.Component {
	return component.Must(component.New(func(context.Context) (*tree.Tree, error) {
		return tree.New([]string{"<p>board</p>"}), nil
	}))
}

// TestAnInlinedEntryRunsWithoutAWalk checks that an event whose full name has
// an entry in the page's table runs there, with the component's =lv=, and that
// the page does not need =DispatchTarget= for it. Without it =dispatch= could
// walk before its lookup of the full name, and the inlined entry would be dead
// code.
func TestAnInlinedEntryRunsWithoutAWalk(t *testing.T) {
	ran := make(chan string, 1)
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/board", inlinedBoardPage, func(live.Ctx) (*inlinedBoard, error) {
		return &inlinedBoard{Right: pinger{ran: ran}}, nil
	}))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	conn, id := probeJoined(t, srv, "/board")
	defer conn.Close()
	event := fmt.Sprintf(`["1","2","lv:%s","event",{"type":"click","event":"Right/pinger:Ping","value":{}}]`, id)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(event)); err != nil {
		t.Fatal(err)
	}
	if got := replyEvent(t, conn); got != `"phx_reply"` {
		t.Fatalf("the event answered %s, want phx_reply", got)
	}
	if got := <-ran; got != "Right" {
		t.Fatalf("the handler ran under id %q, want Right", got)
	}
}
