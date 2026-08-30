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

	"github.com/gorilla/websocket"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

type greeting struct{}

func greetingPage(*greeting) component.Component {
	return component.Must(component.New(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, "<h1>Hello, world!</h1>")
		return err
	}, func(context.Context) (*tree.Tree, error) {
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

// deadRender fetches the page and returns the container id and the session
// token the client echoes back.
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
	return match(t, `id="(phx-[^"]+)"`, body), match(t, `data-phx-session="([^"]+)"`, body)
}

func match(t *testing.T, pattern string, body []byte) string {
	t.Helper()
	m := regexp.MustCompile(pattern).FindSubmatch(body)
	if m == nil {
		t.Fatalf("no %s in the dead render", pattern)
	}
	return string(m[1])
}
