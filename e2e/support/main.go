// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/bilus/live-templ/devtool"
	"github.com/bilus/live-templ/live"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:4004", "the address to serve on")
	development := flag.Bool("development", false, "serve in development mode")
	restartable := flag.Bool("restartable", false, "exit on POST /restart, for restartable.sh")
	flag.Parse()
	var opts []live.AppOption
	if *development {
		opts = append(opts, devtool.Enable())
	}
	app := live.NewApp(opts...)
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/hello", helloComponent, mountHello))
	mux.Handle(app.Handler("/counter", counterComponent, mountCounter))
	mux.Handle(app.Handler("/board", boardComponent, mountBoard))
	mux.Handle(app.Handler("/walk", walkComponent, mountWalk))
	mux.Handle(app.Handler("/bar", barComponent, mountBar))
	mux.Handle(app.Handler("/raw", rawComponent, mountRaw))
	mux.Handle(app.Handler("/list", listComponent, mountList))
	mux.Handle(app.Handler("/list-empty", listComponent, mountEmptyList))
	mux.Handle(app.Handler("/list-dup", listComponent, mountDupList))
	mux.Handle(app.Handler("/rows", rowsComponent, mountRows))
	mux.Handle(app.Handler("/grid", gridComponent, mountGrid))
	mux.Handle(app.Handler("/cond", condComponent, mountCond))
	mux.Handle(app.Handler("/cond-edge", condEdgeComponent, mountCondEdge))
	mux.Handle(app.Handler("/cond-attrs", condAttrsComponent, mountCondAttrs))
	mux.Handle(app.Handler("/users/{dir}", usersComponent, mountUsers))
	mux.Handle(app.Handler("/twins/{name}", twinsComponent, mountTwins))
	mux.Handle(app.Handler("/greet", greetComponent, mountGreeter))
	mux.Handle(app.Handler("/signup", signupComponent, mountSignup))
	mux.Handle(app.Handler("/signup-on-submit", signupOnSubmitComponent, mountSignupOnSubmit))
	mux.Handle(app.Handler("/dev/probe", devProbeComponent, mountDevProbe))
	mux.Handle(app.Handler("/dev/crash", devProbeComponent, mountDevCrash))
	mux.Handle(app.Handler("/dev/join-crash", devProbeComponent, mountDevJoinCrash))
	mux.Handle(app.Assets())
	mux.Handle(app.Socket())
	if *restartable {
		mux.HandleFunc("POST /restart", restart)
	}
	log.Printf("fixture server on http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

// restart answers with 204 and exits after 100 ms to let the response
// complete before restartable.sh starts the next server process.
func restart(w http.ResponseWriter, _ *http.Request) {
	time.AfterFunc(100*time.Millisecond, func() { os.Exit(0) })
	w.WriteHeader(http.StatusNoContent)
}
