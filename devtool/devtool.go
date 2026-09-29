// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package devtool is development mode's page: devtools, which the dead
// render puts beside every page, shows the page's warnings and crash reports.
package devtool

import (
	"context"
	"strconv"
	"strings"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// Enable turns on development mode: devtools goes beside every page.
func Enable() live.AppOption { return live.WithDevTools(devtoolsComponent, mount) }

// devtools is the state of the devtools view: the warnings that the
// page's views sent, and whether their panel is open.
type devtools struct {
	Warnings []interpreter.Warning
	Open     bool
}

// mount starts devtools without warnings, with the panel closed.
func mount(live.Ctx) (*devtools, error) { return &devtools{}, nil }

// HandleServerEvent keeps the warnings that a view sends.
func (d *devtools) HandleServerEvent(lv live.Ctx, e live.ServerEvent) {
	if w, ok := e.Payload.(interpreter.Warnings); ok {
		d.Warnings = append(d.Warnings, w.List...)
	}
}

// Toggle opens the warnings panel, or closes it.
func (d *devtools) Toggle(lv live.Ctx) { d.Open = !d.Open }

// count returns the badge's text: the number of warnings, or nothing
// without warnings.
func (d *devtools) count() string {
	if len(d.Warnings) == 0 {
		return ""
	}
	return strconv.Itoa(len(d.Warnings))
}

// attrsText writes a warning's attributes as key=value pairs.
func attrsText(attrs [][2]string) string {
	pairs := make([]string, 0, len(attrs))
	for _, a := range attrs {
		pairs = append(pairs, a[0]+"="+a[1])
	}
	return strings.Join(pairs, " ")
}

// devtoolsComponent returns the devtools page's component.
func devtoolsComponent(lv live.Ctx, d *devtools) live.Component {
	return component.Must(component.New(devtoolsPage(lv, d).Render, func(context.Context) (*tree.Tree, error) {
		return devtoolsPageTree(lv, d)
	}))
}
