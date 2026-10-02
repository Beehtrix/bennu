module poc

go 1.27

require (
	github.com/a-h/templ v0.3.1020
	github.com/bilus/live-templ v0.0.0
)

require github.com/gorilla/websocket v1.5.3 // indirect

replace github.com/bilus/live-templ => /Users/bilus/dev/bilus/live-templ2

// TinyGo cannot compile gorilla/websocket, and live imports it.
replace github.com/gorilla/websocket => ./stubws
