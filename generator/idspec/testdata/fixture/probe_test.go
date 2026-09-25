// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package p_test

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	p "fixture/page"

	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/live"
	"github.com/gorilla/websocket"
)

var (
	// mu guards nextOn and lastState against the server's goroutines.
	mu sync.Mutex
	// nextOn holds the On value of the next mounted state.
	nextOn bool
	// lastState holds the most recently mounted state.
	lastState *p.B
)

// mount builds a fresh page state with the chosen On value.
func mount(live.Ctx) (*p.B, error) {
	mu.Lock()
	defer mu.Unlock()
	lastState = p.NewB(nextOn)
	return lastState, nil
}

// choose sets the On value for the next mount.
func choose(on bool) {
	mu.Lock()
	defer mu.Unlock()
	nextOn = on
}

// latest returns the most recently mounted state.
func latest() *p.B {
	mu.Lock()
	defer mu.Unlock()
	return lastState
}

// report holds the page's event names, the changed fields of each, and errors.
type report struct {
	Events []string `json:"events"`
	Routes []string `json:"routes"`
	Errors []string `json:"errors"`
}

func newReport(events, routes, errs []string) report {
	return report{Events: events, Routes: routes, Errors: errs}
}

// TestProbe writes report.json with the page's events and their routes.
func TestProbe(t *testing.T) {
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/page", p.PageComponent, mount))
	mux.Handle(app.Socket())
	srv := httptest.NewServer(mux)
	defer srv.Close()

	events, ons, errs := []string{}, []bool{}, []string{}
	for _, on := range []bool{false, true} {
		names, err := pageEvents(t, srv, on)
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		if name, ok := repeated(names); ok {
			errs = append(errs, fmt.Sprintf("with On %v two components share the event %s", on, name))
		}
		earlier := slices.Clone(events)
		for _, name := range names {
			if !slices.Contains(earlier, name) {
				events = append(events, name)
				ons = append(ons, on)
			}
		}
	}
	routes := []string{}
	for i, name := range events {
		route, err := routeOf(srv, name, ons[i])
		if err != nil {
			errs = append(errs, err.Error())
		}
		routes = append(routes, route)
	}
	data, err := json.Marshal(newReport(events, routes, errs))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("report.json", data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// eventName matches the event name in a phx-click attribute.
var eventName = regexp.MustCompile(`phx-click="([^"]*)"`)

// pageEvents returns the dead render's event names after comparing them with the live tree's.
func pageEvents(t *testing.T, srv *httptest.Server, on bool) ([]string, error) {
	body, err := deadRender(srv, on)
	if err != nil {
		return nil, err
	}
	dead := eventsIn(body)
	lv := interpreter.NewCtx(t.Context(), "/page", &url.URL{Path: "/page"}, nil, false)
	tr, err := p.PageComponent(lv, p.NewB(on)).RenderTree(t.Context())
	if err != nil {
		return nil, err
	}
	if inTree := eventsIn(string(tr.MarshalHTML())); !slices.Equal(dead, inTree) {
		return nil, fmt.Errorf("with On %v the dead render has %v and the live tree %v", on, dead, inTree)
	}
	return dead, nil
}

// repeated returns the first name that appears twice in the list.
func repeated(names []string) (string, bool) {
	seen := map[string]bool{}
	for _, name := range names {
		if seen[name] {
			return name, true
		}
		seen[name] = true
	}
	return "", false
}

// eventsIn returns the unescaped event names in the markup, in order.
func eventsIn(markup string) []string {
	names := []string{}
	for _, m := range eventName.FindAllStringSubmatch(markup, -1) {
		names = append(names, html.UnescapeString(m[1]))
	}
	return names
}

// deadRender returns the body of the page's dead render with the On value.
func deadRender(srv *httptest.Server, on bool) (string, error) {
	choose(on)
	resp, err := http.Get(srv.URL + "/page")
	if err != nil {
		return "", err
	}
	body, err := io.ReadAll(resp.Body)
	if err = errors.Join(err, resp.Body.Close()); err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the dead render answered %s: %s", resp.Status, body)
	}
	return string(body), nil
}

// routeOf sends the event to a freshly joined page and returns the changed fields.
func routeOf(srv *httptest.Server, name string, on bool) (string, error) {
	conn, id, err := join(srv, on)
	if err != nil {
		return "", err
	}
	route, err := send(conn, id, name)
	return route, errors.Join(err, conn.Close())
}

// send sends the event over the connection and returns the changed fields.
func send(conn *websocket.Conn, id, name string) (string, error) {
	frame := fmt.Sprintf(`["1","2","lv:%s","event",{"type":"click","event":%q,"value":{}}]`, id, name)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
		return "", err
	}
	reply, err := replyEvent(conn)
	if err != nil {
		return "", err
	}
	if reply != `"phx_reply"` {
		return "crash", fmt.Errorf("the event %s got %s", name, reply)
	}
	return changed(latest()), nil
}

// join mounts the page over a websocket, returning the connection and the view's id.
func join(srv *httptest.Server, on bool) (*websocket.Conn, string, error) {
	body, err := deadRender(srv, on)
	if err != nil {
		return nil, "", err
	}
	id, session := match(`id="(phx-[^"]+)"`, body), match(`data-phx-session="([^"]+)"`, body)
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http")+"/live/websocket?vsn=2.0.0", nil)
	if err != nil {
		return nil, "", err
	}
	msg := fmt.Sprintf(`["1","1","lv:%s","phx_join",{"session":%q,"url":%q}]`, id, session, srv.URL+"/page")
	if err := conn.WriteMessage(websocket.TextMessage, []byte(msg)); err != nil {
		return nil, "", errors.Join(err, conn.Close())
	}
	if _, err := replyEvent(conn); err != nil {
		return nil, "", errors.Join(err, conn.Close())
	}
	return conn, id, nil
}

// replyEvent returns the event of the next frame, waiting five seconds at most.
func replyEvent(conn *websocket.Conn) (string, error) {
	if err := conn.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return "", err
	}
	_, data, err := conn.ReadMessage()
	if err != nil {
		return "", err
	}
	var frame [5]json.RawMessage
	if err := json.Unmarshal(data, &frame); err != nil {
		return "", err
	}
	return string(frame[3]), nil
}

// match returns the pattern's first group in the body, or nothing.
func match(pattern, body string) string {
	m := regexp.MustCompile(pattern).FindStringSubmatch(body)
	if m == nil {
		return ""
	}
	return m[1]
}

// changed returns the paths of the changed counters, joined by +, or none.
func changed(b *p.B) string {
	counts := map[string]int{}
	countersOf(reflect.ValueOf(b), "", counts)
	paths := []string{}
	for path, n := range counts {
		if n != 0 {
			paths = append(paths, path)
		}
	}
	if len(paths) == 0 {
		return "none"
	}
	sort.Strings(paths)
	return strings.Join(paths, "+")
}

// countersOf records each counter N by its struct's field path, b for the page.
func countersOf(v reflect.Value, path string, counts map[string]int) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			countersOf(v.Elem(), path, counts)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			field := v.Type().Field(i)
			switch {
			case !field.IsExported():
			case field.Name == "N":
				counts[cmp.Or(path, "b")] = int(v.Field(i).Int())
			default:
				countersOf(v.Field(i), below(path, field.Name), counts)
			}
		}
	case reflect.Slice:
		for i := range v.Len() {
			countersOf(v.Index(i), below(path, strconv.Itoa(i)), counts)
		}
	case reflect.Map:
		for _, key := range v.MapKeys() {
			countersOf(v.MapIndex(key), below(path, fmt.Sprint(key)), counts)
		}
	}
}

// below returns the path of a field or an element under the path.
func below(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}
