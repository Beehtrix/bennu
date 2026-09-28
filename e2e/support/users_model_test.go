// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/bilus/live-templ/live"
	"github.com/gorilla/websocket"
	"pgregory.net/rapid"
)

// oracle is what the user should see: the directory as the handlers build it.
type oracle struct {
	next int
	dir  []User
}

func newOracle(names ...string) *oracle {
	o := &oracle{}
	for _, name := range names {
		o.add(name)
	}
	return o
}

// add stores an active user under the next id.
func (o *oracle) add(name string) {
	o.next++
	o.dir = append(o.dir, User{ID: o.next, Name: name, Active: true})
}

// toggle flips the user with the id.
func (o *oracle) toggle(id int) {
	for i := range o.dir {
		if o.dir[i].ID == id {
			o.dir[i].Active = !o.dir[i].Active
		}
	}
}

// ids lists the users' ids.
func (o *oracle) ids() []int {
	ids := make([]int, len(o.dir))
	for i, u := range o.dir {
		ids[i] = u.ID
	}
	return ids
}

// view lists the rows as the page shows them, name and status.
func (o *oracle) view() []string {
	rows := make([]string, len(o.dir))
	for i, u := range o.dir {
		rows[i] = u.Name + " " + status(u)
	}
	return rows
}

// client holds the rows as the browser would, from the payloads' stream operations.
type client struct {
	statics   []string
	templates map[string]any
	rows      []clientRow
}

// clientRow is a row the client holds, by its DOM id.
type clientRow struct{ id, html string }

func newClient() *client { return &client{} }

// apply reads a payload, rendered or diff, and applies its stream's inserts.
func (c *client) apply(t *testing.T, payload []byte) {
	t.Helper()
	var root map[string]any
	if err := json.Unmarshal(payload, &root); err != nil {
		t.Fatal(err)
	}
	if p, ok := root["p"].(map[string]any); ok {
		c.templates = p
	}
	list := streamNode(root)
	if list == nil {
		return
	}
	if s, ok := list["s"].([]any); ok {
		c.statics = texts(s)
	}
	ops := list["stream"].([]any)
	inserts := ops[1].([]any)
	keyed := list["k"].(map[string]any)
	for i, insert := range inserts {
		id := insert.([]any)[0].(string)
		row := c.stitchRow(keyed[strconv.Itoa(i)].(map[string]any))
		if j := slices.IndexFunc(c.rows, func(r clientRow) bool { return r.id == id }); j >= 0 {
			c.rows[j].html = row
			continue
		}
		c.rows = append(c.rows, clientRow{id: id, html: row})
	}
}

// stitchRow joins the list's statics with a row's dynamics.
func (c *client) stitchRow(row map[string]any) string {
	var b strings.Builder
	b.WriteString(c.statics[0])
	for i := 1; i < len(c.statics); i++ {
		b.WriteString(c.stitch(row[strconv.Itoa(i-1)]))
		b.WriteString(c.statics[i])
	}
	return b.String()
}

// stitch renders a dynamic, text or a nested tree by its statics.
func (c *client) stitch(v any) string {
	m, ok := v.(map[string]any)
	if !ok {
		return v.(string)
	}
	statics, ok := m["s"].([]any)
	if !ok {
		statics = c.templates[strconv.Itoa(int(m["s"].(float64)))].([]any)
	}
	var b strings.Builder
	b.WriteString(statics[0].(string))
	for i := 1; i < len(statics); i++ {
		b.WriteString(c.stitch(m[strconv.Itoa(i-1)]))
		b.WriteString(statics[i].(string))
	}
	return b.String()
}

// view lists the rows' names and statuses, in order.
func (c *client) view() []string {
	rows := make([]string, len(c.rows))
	for i, r := range c.rows {
		rows[i] = nameCell.FindStringSubmatch(r.html)[1] + " " + statusCell.FindStringSubmatch(r.html)[1]
	}
	return rows
}

var (
	nameCell   = regexp.MustCompile(`class="name">([^<]*)<`)
	statusCell = regexp.MustCompile(`class="status">([^<]*)<`)
)

// streamNode finds the streamed list in a payload, the object with a "stream" key.
func streamNode(v any) map[string]any {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	if _, ok := m["stream"]; ok {
		return m
	}
	for _, child := range m {
		if found := streamNode(child); found != nil {
			return found
		}
	}
	return nil
}

// texts converts a decoded JSON array of strings.
func texts(items []any) []string {
	list := make([]string, len(items))
	for i, item := range items {
		list[i] = item.(string)
	}
	return list
}

// driver speaks the client's protocol to a users page.
type driver struct {
	t    *testing.T
	srv  *httptest.Server
	conn *websocket.Conn
	id   string
	ref  int
}

// newDriver serves a fresh users page, joins it, and returns the join's rendered.
func newDriver(t *testing.T) (*driver, []byte) {
	t.Helper()
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/users", usersComponent, mountUsers))
	mux.Handle(app.Socket())
	d := &driver{t: t, srv: httptest.NewServer(mux)}
	resp, err := http.Get(d.srv.URL + "/users")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if err := resp.Body.Close(); err != nil {
		t.Fatal(err)
	}
	d.id = d.match(`id="(phx-[^"]+)"`, body)
	session := d.match(`data-phx-session="([^"]+)"`, body)
	d.conn, _, err = websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(d.srv.URL, "http")+"/live/websocket?vsn=2.0.0", nil)
	if err != nil {
		t.Fatal(err)
	}
	join := fmt.Sprintf(`["1","1","lv:%s","phx_join",{"session":%q,"url":%q}]`, d.id, session, d.srv.URL+"/users")
	return d, d.send(join, "rendered")
}

// close closes the socket and stops the server.
func (d *driver) close() {
	if err := d.conn.Close(); err != nil {
		d.t.Error(err)
	}
	d.srv.Close()
}

// match returns the first group of the pattern in the body.
func (d *driver) match(pattern string, body []byte) string {
	d.t.Helper()
	m := regexp.MustCompile(pattern).FindSubmatch(body)
	if m == nil {
		d.t.Fatalf("no %s in the dead render", pattern)
	}
	return string(m[1])
}

// click sends a click event with its values and returns the diff.
func (d *driver) click(event string, values map[string]string) []byte {
	d.t.Helper()
	encoded, err := json.Marshal(values)
	if err != nil {
		d.t.Fatal(err)
	}
	return d.event(fmt.Sprintf(`{"type":"click","event":%q,"value":%s}`, event, encoded))
}

// submit sends a form event with the inputs as a query string.
func (d *driver) submit(event, query string) []byte {
	d.t.Helper()
	return d.event(fmt.Sprintf(`{"type":"form","event":%q,"value":%q}`, event, query))
}

// event sends an event frame and returns the reply's diff.
func (d *driver) event(body string) []byte {
	d.t.Helper()
	d.ref++
	return d.send(fmt.Sprintf(`["1","%d","lv:%s","event",%s]`, d.ref+1, d.id, body), "diff")
}

// send writes a frame and returns the named payload of the reply's response.
func (d *driver) send(frame, payload string) []byte {
	d.t.Helper()
	if err := d.conn.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
		d.t.Fatal(err)
	}
	_, data, err := d.conn.ReadMessage()
	if err != nil {
		d.t.Fatal(err)
	}
	var reply [5]json.RawMessage
	if err := json.Unmarshal(data, &reply); err != nil {
		d.t.Fatal(err)
	}
	if string(reply[3]) != `"phx_reply"` {
		d.t.Fatalf("the frame %s got %s", frame, reply[3])
	}
	var response struct {
		Response map[string]json.RawMessage `json:"response"`
	}
	if err := json.Unmarshal(reply[4], &response); err != nil {
		d.t.Fatal(err)
	}
	return response.Response[payload]
}

// TestUsersMatchTheModel runs random adds and toggles against the page and the oracle.
func TestUsersMatchTheModel(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		d, joined := newDriver(t)
		defer d.close()
		o, c := newOracle("ada", "grace", "linus"), newClient()
		c.apply(t, joined)
		rt.Repeat(map[string]func(*rapid.T){
			"add": func(rt *rapid.T) {
				name := rapid.StringMatching(`[a-z]{1,8}`).Draw(rt, "name")
				o.add(name)
				c.apply(t, d.submit("users:Add", "name="+name))
			},
			"toggle": func(rt *rapid.T) {
				id := rapid.SampledFrom(o.ids()).Draw(rt, "id")
				o.toggle(id)
				c.apply(t, d.click("users:Toggle", map[string]string{"id": strconv.Itoa(id)}))
			},
			"": func(rt *rapid.T) {
				if got, want := c.view(), o.view(); !slices.Equal(got, want) {
					rt.Fatalf("the client shows %v, the oracle %v", got, want)
				}
			},
		})
	})
}
