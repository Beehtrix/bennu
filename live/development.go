// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"github.com/bilus/live-templ/devtool"
	"github.com/bilus/live-templ/interpreter"
)

// pageOptions returns the options of a page's interpreter: in development
// mode, the page sends its warnings to the development channel's topic.
func (app App) pageOptions() []interpreter.Option {
	if !app.development {
		return nil
	}
	return []interpreter.Option{interpreter.WithWarningsTo(devtool.Topic)}
}

// pageMonitors returns a page process's monitors: the development channel's
// topic in development mode.
func (app App) pageMonitors() []string {
	// HOLE(2): the development channel's topic, in development mode
	return nil
}
