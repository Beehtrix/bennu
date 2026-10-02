package cidsprobe_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

type greeting struct{}

func greetingPage(live.Ctx, *greeting) live.Component {
	return component.Must(component.New(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, "<h1>Hello, world!</h1>")
		return err
	}, func(context.Context) (*tree.Tree, error) {
		return tree.New([]string{"<h1>Hello, world!</h1>"}), nil
	}))
}

func mountGreeting(live.Ctx) (*greeting, error) { return &greeting{}, nil }

// TestServerAnswerToCidsWillDestroy records what today's server answers to
// the client's cids_will_destroy frame.
func TestServerAnswerToCidsWillDestroy(t *testing.T) {
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/hello", greetingPage, mountGreeting))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/hello")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	id := string(regexp.MustCompile(`id="(phx-[^"]+)"`).FindSubmatch(body)[1])
	session := string(regexp.MustCompile(`data-phx-session="([^"]+)"`).FindSubmatch(body)[1])

	conn, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+"/live/websocket?vsn=2.0.0", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	join := fmt.Sprintf(`["1","1","lv:%s","phx_join",{"session":%q,"url":%q}]`, id, session, srv.URL+"/hello")
	if err := conn.WriteMessage(websocket.TextMessage, []byte(join)); err != nil {
		t.Fatal(err)
	}
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("join reply: %s", data)

	frame := fmt.Sprintf(`["1","2","lv:%s","cids_will_destroy",{"cids":[2]}]`, id)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
		t.Fatal(err)
	}
	if err := conn.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	_, data, err = conn.ReadMessage()
	if err != nil {
		t.Logf("no answer to cids_will_destroy within 3s: %v", err)
		return
	}
	t.Logf("answer to cids_will_destroy: %s", data)
}
