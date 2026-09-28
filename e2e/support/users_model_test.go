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

// oracle holds the directory and the page's expected rows.
type oracle struct {
	next int
	dir  []User
	rows []User
}

// remove drops the user with the id, and its row.
func (o *oracle) remove(id int) {
	gone := func(u User) bool { return u.ID == id }
	o.dir, o.rows = slices.DeleteFunc(o.dir, gone), slices.DeleteFunc(o.rows, gone)
}

// addAt stores a user and puts its row at the position.
func (o *oracle) addAt(name string, at int) {
	o.next++
	u := User{ID: o.next, Name: name, Active: true}
	o.dir = append(o.dir, u)
	if at < 0 || at >= len(o.rows) {
		o.rows = append(o.rows, u)
		return
	}
	o.rows = slices.Insert(o.rows, at, u)
}

// showAll shows the whole directory, for a reload or a reconnect.
func (o *oracle) showAll() { o.rows = slices.Clone(o.dir) }

// count returns the directory's size as the page shows it.
func (o *oracle) count() string { return strconv.Itoa(len(o.dir)) }

func newOracle(names ...string) *oracle {
	o := &oracle{}
	for _, name := range names {
		o.addAt(name, -1)
	}
	return o
}

// add stores an active user, appends its row and keeps the last five rows.
func (o *oracle) add(name string) {
	o.addAt(name, -1)
	if len(o.rows) > 5 {
		o.rows = o.rows[len(o.rows)-5:]
	}
}

// toggle flips the user with the id, and its row when shown.
func (o *oracle) toggle(id int) {
	for _, users := range [][]User{o.dir, o.rows} {
		for i := range users {
			if users[i].ID == id {
				users[i].Active = !users[i].Active
			}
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
	rows := make([]string, len(o.rows))
	for i, u := range o.rows {
		rows[i] = u.Name + " " + status(u)
	}
	return rows
}

// client holds the page's tree and rows, like the browser.
type client struct {
	root      map[string]any
	statics   []string
	templates map[string]any
	rows      []clientRow
}

// clientRow is a row on the client, by its DOM id.
type clientRow struct{ id, html string }

func newClient() *client { return &client{} }

// apply reads a payload, rendered or diff, and applies its stream's operations.
func (c *client) apply(t *testing.T, payload []byte, join bool) {
	t.Helper()
	var decoded map[string]any
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatal(err)
	}
	if p, ok := decoded["p"].(map[string]any); ok {
		c.templates = p
	}
	if join {
		c.root, c.rows = decoded, nil
	} else {
		merge(c.root, decoded)
	}
	list := streamNode(decoded)
	if list == nil {
		return
	}
	if s, ok := list["s"].([]any); ok {
		c.statics = texts(s)
	}
	ops := list["stream"].([]any)
	if len(ops) > 3 {
		c.rows = nil
	}
	for _, id := range ops[2].([]any) {
		c.rows = slices.DeleteFunc(c.rows, func(r clientRow) bool { return r.id == id.(string) })
	}
	keyed := list["k"].(map[string]any)
	for i, insert := range ops[1].([]any) {
		fields := insert.([]any)
		id := fields[0].(string)
		c.insert(clientRow{id: id, html: c.stitchRow(keyed[strconv.Itoa(i)].(map[string]any))}, fields)
	}
}

// insert updates a row in place, or adds one at its position.
func (c *client) insert(row clientRow, fields []any) {
	if j := slices.IndexFunc(c.rows, func(r clientRow) bool { return r.id == row.id }); j >= 0 {
		c.rows[j] = row
		return
	}
	if fields[3] != nil {
		return
	}
	switch at := int(fields[1].(float64)); {
	case at < -1:
		return
	case at == -1 || at >= len(c.rows):
		c.rows = append(c.rows, row)
	default:
		c.rows = slices.Insert(c.rows, at, row)
	}
	limit, limited := fields[2].(float64)
	switch keep := int(limit); {
	case limited && keep < 0 && len(c.rows) > -keep:
		c.rows = c.rows[len(c.rows)+keep:]
	case limited && keep >= 0 && len(c.rows) > keep:
		c.rows = c.rows[:keep]
	}
}

// merge merges a diff into the rendered tree, replacing a value with statics.
func merge(target, diff map[string]any) {
	for key, value := range diff {
		nested, ok := value.(map[string]any)
		existing, had := target[key].(map[string]any)
		if ok && had && nested["s"] == nil {
			merge(existing, nested)
			continue
		}
		target[key] = value
	}
}

// count reads the slot after the static that opens the count element.
func (c *client) count() string {
	statics := texts(c.root["s"].([]any))
	for i, s := range statics {
		if strings.HasSuffix(s, `id="count">`) {
			return c.root[strconv.Itoa(i)].(string)
		}
	}
	return "no count"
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

// driver sends the client's frames to a users page.
type driver struct {
	t       *testing.T
	srv     *httptest.Server
	conn    *websocket.Conn
	url     string
	id      string
	session string
	joins   int
	ref     int
}

// runs counts the property's runs, so each gets a directory of its own.
var runs int

// newDriver serves a fresh users page, joins it, and returns the join's rendered.
func newDriver(t *testing.T) (*driver, []byte) {
	t.Helper()
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/users/{dir}", usersComponent, mountUsers))
	mux.Handle(app.Socket())
	runs++
	d := &driver{t: t, srv: httptest.NewServer(mux)}
	d.url = d.srv.URL + "/users/model-" + strconv.Itoa(runs)
	resp, err := http.Get(d.url)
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
	d.session = d.match(`data-phx-session="([^"]+)"`, body)
	return d, d.join()
}

// join opens the socket and joins the page, and returns the join's rendered.
func (d *driver) join() []byte {
	d.t.Helper()
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(d.srv.URL, "http")+"/live/websocket?vsn=2.0.0", nil)
	if err != nil {
		d.t.Fatal(err)
	}
	d.conn = conn
	d.joins++
	d.ref++
	join := fmt.Sprintf(`["%d","%d","lv:%s","phx_join",{"session":%q,"url":%q}]`, d.joins, d.ref, d.id, d.session, d.url)
	return d.send(join, "rendered")
}

// reconnect drops the socket and joins again, like the client.
func (d *driver) reconnect() []byte {
	d.t.Helper()
	if err := d.conn.Close(); err != nil {
		d.t.Fatal(err)
	}
	return d.join()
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
	return d.send(fmt.Sprintf(`["%d","%d","lv:%s","event",%s]`, d.joins, d.ref, d.id, body), "diff")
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

// TestUsersMatchTheModel runs random actions against the page and the oracle.
func TestUsersMatchTheModel(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		d, joined := newDriver(t)
		defer d.close()
		o, c := newOracle("ada", "grace", "linus"), newClient()
		c.apply(t, joined, true)
		rt.Repeat(map[string]func(*rapid.T){
			"add": func(rt *rapid.T) {
				name := rapid.StringMatching(`[a-z]{1,8}`).Draw(rt, "name")
				o.add(name)
				c.apply(t, d.submit("users:Add", "name="+name), false)
			},
			"addAt": func(rt *rapid.T) {
				name := rapid.StringMatching(`[a-z]{1,8}`).Draw(rt, "name")
				at := rapid.IntRange(-3, 7).Draw(rt, "at")
				o.addAt(name, at)
				c.apply(t, d.click("users:AddAt", map[string]string{"name": name, "at": strconv.Itoa(at)}), false)
			},
			"toggle": func(rt *rapid.T) {
				if len(o.dir) == 0 {
					rt.Skip("no user to toggle")
				}
				id := rapid.SampledFrom(o.ids()).Draw(rt, "id")
				o.toggle(id)
				c.apply(t, d.click("users:Toggle", map[string]string{"id": strconv.Itoa(id)}), false)
			},
			"remove": func(rt *rapid.T) {
				if len(o.dir) == 0 {
					rt.Skip("no user to remove")
				}
				id := rapid.SampledFrom(o.ids()).Draw(rt, "id")
				o.remove(id)
				c.apply(t, d.click("users:Remove", map[string]string{"id": strconv.Itoa(id)}), false)
			},
			"reload": func(rt *rapid.T) {
				o.showAll()
				c.apply(t, d.click("users:Reload", map[string]string{}), false)
			},
			"reconnect": func(rt *rapid.T) {
				o.showAll()
				c.apply(t, d.reconnect(), true)
			},
			"": func(rt *rapid.T) {
				if got, want := c.view(), o.view(); !slices.Equal(got, want) {
					rt.Fatalf("the client shows %v, the oracle %v", got, want)
				}
				if got, want := c.count(), o.count(); got != want {
					rt.Fatalf("the client counts %s, the oracle %s", got, want)
				}
			},
		})
	})
}
