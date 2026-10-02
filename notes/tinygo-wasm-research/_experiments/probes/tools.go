//go:build tools

// Package probes lists the probed packages for go mod tidy.
package probes

import (
	_ "github.com/a-h/templ"
	_ "github.com/a-h/templ/runtime"
	_ "github.com/bilus/live-templ/component"
	_ "github.com/bilus/live-templ/devtool"
	_ "github.com/bilus/live-templ/engine"
	_ "github.com/bilus/live-templ/form"
	_ "github.com/bilus/live-templ/generator"
	_ "github.com/bilus/live-templ/gosrc"
	_ "github.com/bilus/live-templ/interpreter"
	_ "github.com/bilus/live-templ/live"
	_ "github.com/bilus/live-templ/message"
	_ "github.com/bilus/live-templ/native"
	_ "github.com/bilus/live-templ/read"
	_ "github.com/bilus/live-templ/stream"
	_ "github.com/bilus/live-templ/templsrc"
	_ "github.com/bilus/live-templ/token"
	_ "github.com/bilus/live-templ/transform"
	_ "github.com/bilus/live-templ/tree"
	_ "github.com/bilus/live-templ/wire"
	_ "github.com/gorilla/websocket"
)
