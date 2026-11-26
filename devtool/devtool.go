// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package devtool provides a development view alongside each page.
// It displays warnings and crash reports from the page's processes.
package devtool

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/stream"
)

// Enable adds the devtools view to each page.
func Enable() bennu.AppOption { return bennu.WithDevTools(devtoolsPageTree, mount) }

// devtools holds the warnings and crash report displayed for a page.
// Open controls the warnings panel; URL supplies the destination for
// its crash panel's Refresh link.
type devtools struct {
	// Warnings streams warnings with a panel limit of warningLimit rows.
	// Seen counts every warning received for the badge.
	Warnings *stream.Stream[warning]
	Seen     int
	Open     bool
	// Crash holds the latest report, or nil.
	Crash *bennu.CrashReport
	URL   string
}

// warningLimit caps the panel's row count.
const warningLimit = 100

// warning pairs an bennu.Warning with its number among all warnings received.
type warning struct {
	n int
	bennu.Warning
}

// warningKey returns the warning's number as its stream key.
func warningKey(w warning) any { return w.n }

// newDevtools creates the state for url and a crash report, which may be nil.
func newDevtools(url string, crash *bennu.CrashReport) *devtools {
	return &devtools{Warnings: stream.New("warnings", warningKey), URL: url, Crash: crash}
}

// mount initializes devtools from the request URL and the session's crash
// report, if present, through newDevtools.
func mount(lv bennu.Ctx) (*devtools, error) {
	crash, ok, err := lv.LookupCrash()
	if err != nil {
		return nil, err
	}
	if !ok {
		return newDevtools(lv.URL.String(), nil), nil
	}
	return newDevtools(lv.URL.String(), &crash), nil
}

// HandleServerEvent counts and streams warnings from a view, or replaces
// the crash report when a Down payload includes one.
func (d *devtools) HandleServerEvent(lv bennu.Ctx, e bennu.ServerEvent) {
	switch p := e.Payload.(type) {
	case bennu.Warnings:
		for _, w := range p.List {
			d.Seen++
			d.Warnings.Insert(warning{n: d.Seen, Warning: w}, stream.Limit(-warningLimit))
		}
	case bennu.Down:
		if p.Crash != nil {
			d.Crash = p.Crash
		}
	}
}

// Toggle switches the warnings panel between open and closed.
func (d *devtools) Toggle(lv bennu.Ctx) { d.Open = !d.Open }

// count formats Seen for the badge, including warnings beyond the panel's limit.
// It returns an empty string before the first warning.
func (d *devtools) count() string {
	if d.Seen == 0 {
		return ""
	}
	return strconv.Itoa(d.Seen)
}

// attrsText joins warning attributes as space-separated key=value pairs.
func attrsText(attrs []bennu.Attr) string {
	pairs := make([]string, 0, len(attrs))
	for _, a := range attrs {
		pairs = append(pairs, a.Key+"="+a.Value)
	}
	return strings.Join(pairs, " ")
}

// valuesText formats event values as key=value pairs in key order.
func valuesText(values map[string]string) string {
	keys := slices.Sorted(maps.Keys(values))
	pairs := make([]string, 0, len(keys))
	for _, k := range keys {
		pairs = append(pairs, k+"="+values[k])
	}
	return strings.Join(pairs, " ")
}

// appFrames selects the application frames from a crash report.
func appFrames(r bennu.CrashReport) []bennu.StackFrame { return framesWhere(r, false) }

// libraryFrames selects the library frames from a crash report.
func libraryFrames(r bennu.CrashReport) []bennu.StackFrame { return framesWhere(r, true) }

// framesWhere selects frames whose Library field equals library.
func framesWhere(r bennu.CrashReport, library bool) []bennu.StackFrame {
	var frames []bennu.StackFrame
	for _, f := range r.Frames {
		if f.Library == library {
			frames = append(frames, f)
		}
	}
	return frames
}

// frameText formats a stack frame as function file:line:column, without the
// parts that the frame lacks.
func frameText(f bennu.StackFrame) string {
	at := fmt.Sprintf("%s:%d", f.File, f.Line)
	// Lines are 1-based but columns are 0-based (because templ counts them that
	// way). A frame with a column of 0 is therefore ambiguous. We decide to
	// treat it as a lack of column information, and omit it from the text.
	if f.Column != 0 {
		at = fmt.Sprintf("%s:%d", at, f.Column)
	}
	if f.Function == "" {
		return at
	}
	return f.Function + " " + at
}
