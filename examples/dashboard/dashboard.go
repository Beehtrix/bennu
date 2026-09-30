// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bilus/live-templ/form"
	"github.com/bilus/live-templ/live"
)

// person supplies a name and avatar initials.
type person struct {
	Name, Initials, Color string
}

func newPerson(name string, i int) person {
	var initials strings.Builder
	for _, word := range strings.Fields(name) {
		initials.WriteString(word[:1])
	}
	return person{Name: name, Initials: initials.String(), Color: fmt.Sprintf("c%d", i%5)}
}

// project holds a sidebar entry and count.
type project struct {
	ID         int
	Name, Slug string
	Open       int
}

func newProject(id int, name string, open int) *project {
	return &project{ID: id, Name: name, Slug: strings.ReplaceAll(strings.ToLower(name), " ", "-"), Open: open}
}

// stat holds the content of a summary card.
type stat struct {
	Label, Value, Delta, Trend string
}

func newStat(label, value, delta, trend string) *stat {
	return &stat{Label: label, Value: value, Delta: delta, Trend: trend}
}

// tab describes a status choice and issue count.
type tab struct {
	Status, Label string
	Count         int
	Active        bool
}

func newTab(status, label string, count int, active bool) tab {
	return tab{Status: status, Label: label, Count: count, Active: active}
}

// label gives an issue tag its name and color.
type label struct {
	Name, Color string
}

func newLabel(name, color string) label { return label{Name: name, Color: color} }

// issue holds the state of an issue row.
type issue struct {
	ID                 int
	Key, Title, Status string
	Priority           int
	Assignee           person
	Labels             []label
	Due                string
	Selected, Archived bool
}

func newIssue(id int, title, status string, priority int, assignee person, labels []label, due string) *issue {
	return &issue{ID: id, Key: fmt.Sprintf("PLAT-%d", 1000+id), Title: title, Status: status, Priority: priority, Assignee: assignee, Labels: labels, Due: due}
}

// Select toggles the selected state of this row.
func (it *issue) Select(lv live.Ctx) { it.Selected = !it.Selected }

// Archive excludes this issue from the table and tab counts.
func (it *issue) Archive(lv live.Ctx) { it.Archived = true }

// event holds the state of an activity entry.
type event struct {
	ID                int
	Actor             person
	Verb, Target, Ago string
	Reactions         int
}

func newEvent(id int, actor person, verb, target, ago string) *event {
	return &event{ID: id, Actor: actor, Verb: verb, Target: target, Ago: ago}
}

// React adds one to this entry's reaction count.
func (e *event) React(lv live.Ctx) { e.Reactions++ }

// member describes a person in the team panel.
type member struct {
	ID     int
	Person person
	Role   string
	Online bool
}

func newMember(id int, p person, role string, online bool) *member {
	return &member{ID: id, Person: p, Role: role, Online: online}
}

// Class returns member classes, including online when applicable.
func (m *member) Class() string {
	if m.Online {
		return "member online"
	}
	return "member"
}

// notification holds inbox text and its read state.
type notification struct {
	ID   int
	Text string
	Read bool
}

func newNotification(id int, text string, read bool) *notification {
	return &notification{ID: id, Text: text, Read: read}
}

// searchForm binds the q input to Query.
type searchForm struct {
	form.Form
	Query string `form:"q"`
}

// Dashboard holds the page state and its lists.
type Dashboard struct {
	Org, Title, Footer string
	Me                 person
	Current            int
	Status             string // chosen status; "all" includes every status
	InboxOpen          bool
	Filter             searchForm
	Projects           []*project
	Stats              []*stat
	Issues             []*issue
	Activity           []*event
	Team               []*member
	Notifications      []*notification
}

var (
	people = []string{"Ada Lovelace", "Grace Hopper", "Alan Turing", "Margaret Hamilton", "Linus Torvalds",
		"Barbara Liskov", "Ken Thompson", "Radia Perlman", "Dennis Ritchie", "Frances Allen",
		"Donald Knuth", "Katherine Johnson", "John Backus", "Adele Goldberg", "Edsger Dijkstra"}
	projectNames = []string{"Platform", "Billing", "Mobile", "Search", "Onboarding", "Data pipeline",
		"Design system", "Growth", "Security", "Infrastructure", "Integrations", "Docs"}
	titles = []string{"Retry logic in the sync worker drops events", "Invoice PDF misses the VAT line",
		"Dark mode colors fail contrast checks", "Search ranks archived projects first",
		"Sign-up form rejects plus addresses", "Nightly export times out on large accounts",
		"Button focus ring missing in Safari", "Webhook signatures fail after key rotation",
		"Rate limiter counts retries twice", "Timezone shifts due dates by a day",
		"Slack integration posts duplicate messages", "API docs show the old pagination"}
	statuses   = []string{"backlog", "todo", "in-progress", "in-review", "done"}
	labelNames = []string{"bug", "feature", "ui", "backend", "perf", "docs", "security"}
	colors     = []string{"red", "green", "blue", "amber", "violet"}
	roles      = []string{"engineer", "designer", "product", "qa"}
	verbs      = []string{"commented on", "moved", "closed", "opened", "assigned"}
)

// newDashboard creates the requested number of issues with fixed data.
// The side panels contain 12 projects, 4 cards, 30 activity entries,
// 15 team members, and 6 notifications.
func newDashboard(issues int) *Dashboard {
	d := &Dashboard{
		Org: "Acme", Title: "Platform: sprint 42", Footer: "© 2026 Acme Inc.",
		Me: newPerson(people[0], 0), Current: 1, Status: "all",
	}
	for i, name := range projectNames {
		d.Projects = append(d.Projects, newProject(i+1, name, (i*7)%23+2))
	}
	d.Stats = []*stat{
		newStat("Open", "128", "+12", "up"),
		newStat("In progress", "34", "-3", "down"),
		newStat("Done this week", "57", "+9", "up"),
		newStat("Cycle time", "3.2d", "-0.4d", "up"),
	}
	for i, name := range people {
		d.Team = append(d.Team, newMember(i+1, newPerson(name, i), roles[i%len(roles)], i%3 == 0))
	}
	for i := 1; i <= issues; i++ {
		var labels []label
		for j := range i % 4 {
			labels = append(labels, newLabel(labelNames[(i+j)%len(labelNames)], colors[(i+j)%len(colors)]))
		}
		assignee := newPerson(people[i%len(people)], i%len(people))
		d.Issues = append(d.Issues, newIssue(i, titles[i%len(titles)], statuses[i%len(statuses)], i%4+1, assignee, labels, fmt.Sprintf("Oct %d", i%28+1)))
	}
	for i := 1; i <= 30; i++ {
		actor := newPerson(people[i%len(people)], i%len(people))
		d.Activity = append(d.Activity, newEvent(i, actor, verbs[i%len(verbs)], fmt.Sprintf("PLAT-%d", 1000+i), fmt.Sprintf("%d min ago", i*7)))
	}
	for i := 1; i <= 6; i++ {
		d.Notifications = append(d.Notifications, newNotification(i, fmt.Sprintf("%s mentioned you in PLAT-%d", people[i], 1000+i), i > 3))
	}
	return d
}

func mountDashboard(live.Ctx) (*Dashboard, error) { return newDashboard(60), nil }

// Search does nothing; form binding has already updated Filter.
func (d *Dashboard) Search(lv live.Ctx) {}

// ToggleInbox toggles the notification list and marks every notification
// read when opening it.
func (d *Dashboard) ToggleInbox(lv live.Ctx) {
	d.InboxOpen = !d.InboxOpen
	if d.InboxOpen {
		for _, n := range d.Notifications {
			n.Read = true
		}
	}
}

// ShowStatus selects a status tab, with "all" covering every status.
func (d *Dashboard) ShowStatus(lv live.Ctx, status string) { d.Status = status }

// Unread returns the number of unread notifications.
func (d *Dashboard) Unread() int {
	n := 0
	for _, x := range d.Notifications {
		if !x.Read {
			n++
		}
	}
	return n
}

// Tabs returns All and each status with unarchived issue counts.
func (d *Dashboard) Tabs() []tab {
	tabs := []tab{newTab("all", "All", d.count(""), d.Status == "all")}
	for _, s := range statuses {
		tabs = append(tabs, newTab(s, s, d.count(s), d.Status == s))
	}
	return tabs
}

// count returns an unarchived issue count; "" includes every status.
func (d *Dashboard) count(status string) int {
	n := 0
	for _, it := range d.Issues {
		if !it.Archived && (status == "" || it.Status == status) {
			n++
		}
	}
	return n
}

// Visible returns unarchived issues matching the chosen status and query.
// The query matches titles or keys without regard to case.
func (d *Dashboard) Visible() []*issue {
	q := strings.ToLower(d.Filter.Query)
	return slices.DeleteFunc(slices.Clone(d.Issues), func(it *issue) bool {
		return it.Archived ||
			d.Status != "all" && it.Status != d.Status ||
			q != "" && !strings.Contains(strings.ToLower(it.Title+" "+it.Key), q)
	})
}
