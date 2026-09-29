// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package devtool is development mode's page: devtools, which the dead
// render puts beside every page, shows the page's warnings and crash reports.
package devtool

import (
	"context"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// Enable turns on development mode: devtools goes beside every page.
func Enable() live.AppOption { return live.WithDevTools(devtoolsComponent, mount) }

// devtools is the state of the devtools page.
type devtools struct{}

// mount starts devtools without warnings.
func mount(live.Ctx) (*devtools, error) { return &devtools{}, nil }

// devtoolsComponent returns the devtools page's component.
func devtoolsComponent(lv live.Ctx, d *devtools) live.Component {
	return component.Must(component.New(devtoolsPage(lv, d).Render, func(context.Context) (*tree.Tree, error) {
		return devtoolsPageTree(lv, d)
	}))
}
