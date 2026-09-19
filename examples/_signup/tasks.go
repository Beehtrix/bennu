// Sketch of the target syntax. livegen does not support it yet.

package main

import (
	"strconv"

	"github.com/bilus/live-templ/form"
	"github.com/bilus/live-templ/live"
)

// tasks is the page state: the new task's form and the rows.
type tasks struct {
	New   taskForm
	Items []*row
	Count string
}

// row is one task in the list, with its own form and its saved title.
type row struct {
	ID    string
	Saved string
	Form  taskForm
}

// taskForm is a task's form, one tagged field per input.
type taskForm struct {
	form.Form

	Title string `form:"title" validate:"required,min=1"`
	Done  bool   `form:"done"`
}

// newRow is a stored task as a row with its form.
func newRow(id, title string, done bool) *row {
	return &row{ID: id, Saved: title, Form: form.New(taskForm{Title: title, Done: done})}
}

// Changed runs on every change event, after the decode and the rules.
func (f *taskForm) Changed(lv live.Ctx) {}

// Add appends a row for a valid new task and starts a new form.
func (s *tasks) Add(lv live.Ctx) {
	if s.New.HasErrors() {
		return
	}
	s.Items = append(s.Items, newRow(nextID(), s.New.Title, false))
	s.New = taskForm{}
	s.Count = strconv.Itoa(len(s.Items))
}

// Save stores a valid row and remembers its title.
func (r *row) Save(lv live.Ctx) {
	if r.Form.HasErrors() {
		return
	}
	r.Saved = r.Form.Title
}

// Reset puts the saved title back into the row's form.
func (r *row) Reset(lv live.Ctx) {
	r.Form = form.New(taskForm{Title: r.Saved, Done: r.Form.Done})
}

// mountTasks loads the stored tasks into their forms.
func mountTasks(lv live.Ctx) (*tasks, error) {
	s := &tasks{}
	for _, t := range storedTasks(lv) {
		s.Items = append(s.Items, newRow(t.ID, t.Title, t.Done))
	}
	s.Count = strconv.Itoa(len(s.Items))
	return s, nil
}

// storedTask is a task as the application's store returns it.
type storedTask struct {
	ID    string
	Title string
	Done  bool
}

// storedTasks stands for the application's store.
func storedTasks(lv live.Ctx) []storedTask { return nil }

// nextID stands for the application's id generator.
func nextID() string { return "" }
