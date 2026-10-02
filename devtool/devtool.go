// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package devtool provides a development view alongside each page.
// It displays warnings and crash reports from the page's processes.
package devtool

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/stream"
	"github.com/bilus/live-templ/tree"
)

// Enable adds the devtools view to each page.
func Enable() live.AppOption { return live.WithDevTools(devtoolsComponent, mount) }

// devtools holds the warnings and crash report displayed for a page.
// Open controls the warnings panel; URL supplies the destination for
// its crash panel's Refresh link.
type devtools struct {
	// Warnings streams warnings with a panel limit of warningLimit rows.
	// Seen counts every warning received for the badge.
	Warnings *stream.Stream[warning]
	Seen     int
	Open     bool
	// Crash contains the latest report, or is empty. The template loops
	// over this slice because live templates do not yet support if.
	// TODO(bilus): make Crash a *interpreter.CrashReport and show the crash
	// panel under an if, once live templates support if.
	Crash []interpreter.CrashReport
	URL   string
}

// warningLimit caps the panel's row count.
const warningLimit = 100

// warning pairs an interpreter.Warning with its number among all warnings received.
type warning struct {
	n int
	interpreter.Warning
}

// warningKey returns the warning's number as its stream key.
func warningKey(w warning) any { return w.n }

// newDevtools creates state for url with the supplied crash reports
// and an empty warning stream keyed by warningKey.
func newDevtools(url string, crash []interpreter.CrashReport) *devtools {
	return &devtools{Warnings: stream.New("warnings", warningKey), URL: url, Crash: crash}
}

// mount initializes devtools from the request URL and the session's crash
// report, if present, through newDevtools.
func mount(lv live.Ctx) (*devtools, error) {
	crash, ok, err := interpreter.SessionCrash(lv)
	if err != nil {
		return nil, err
	}
	if !ok {
		return newDevtools(lv.URL.String(), nil), nil
	}
	return newDevtools(lv.URL.String(), []interpreter.CrashReport{crash}), nil
}

// HandleServerEvent counts and streams warnings from a view, or replaces
// the crash report when a Down payload includes one.
func (d *devtools) HandleServerEvent(lv live.Ctx, e live.ServerEvent) {
	switch p := e.Payload.(type) {
	case interpreter.Warnings:
		for _, w := range p.List {
			d.Seen++
			d.Warnings.Insert(warning{n: d.Seen, Warning: w}, stream.Limit(-warningLimit))
		}
	case interpreter.Down:
		if p.Crash != nil {
			d.Crash = []interpreter.CrashReport{*p.Crash}
		}
	}
}

// Toggle switches the warnings panel between open and closed.
func (d *devtools) Toggle(lv live.Ctx) { d.Open = !d.Open }

// count formats Seen for the badge, including warnings beyond the panel's limit.
// It returns an empty string before the first warning.
func (d *devtools) count() string {
	if d.Seen == 0 {
		return ""
	}
	return strconv.Itoa(d.Seen)
}

// attrsText joins warning attributes as space-separated key=value pairs.
func attrsText(attrs [][2]string) string {
	pairs := make([]string, 0, len(attrs))
	for _, a := range attrs {
		pairs = append(pairs, a[0]+"="+a[1])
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
func appFrames(r interpreter.CrashReport) []interpreter.StackFrame { return framesWhere(r, false) }

// libraryFrames selects the library frames from a crash report.
func libraryFrames(r interpreter.CrashReport) []interpreter.StackFrame { return framesWhere(r, true) }

// framesWhere selects frames whose Library field equals library.
func framesWhere(r interpreter.CrashReport, library bool) []interpreter.StackFrame {
	var frames []interpreter.StackFrame
	for _, f := range r.Frames {
		if f.Library == library {
			frames = append(frames, f)
		}
	}
	return frames
}

// frameText formats a stack frame as function file:line.
func frameText(f interpreter.StackFrame) string {
	return fmt.Sprintf("%s %s:%d", f.Function, f.File, f.Line)
}

// devtoolsComponent builds the component for the devtools view.
func devtoolsComponent(lv live.Ctx, d *devtools) live.Component {
	return component.Must(component.New(func(context.Context) (*tree.Tree, error) {
		return devtoolsPageTree(lv, d)
	}))
}
