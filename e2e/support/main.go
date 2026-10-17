// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/devtool"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:4004", "the address to serve on")
	development := flag.Bool("development", false, "serve in development mode")
	restartable := flag.Bool("restartable", false, "exit on POST /restart, for restartable.sh")
	flag.Parse()
	var opts []bennu.AppOption
	if *development {
		opts = append(opts, devtool.Enable())
	}
	app := bennu.NewApp(opts...)
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/hello", helloTree, mountHello))
	mux.Handle(app.Handler("/counter", counterPageTree, mountCounter))
	mux.Handle(app.Handler("/board", boardPageTree, mountBoard))
	mux.Handle(app.Handler("/walk", walkPageTree, mountWalk))
	mux.Handle(app.Handler("/bar", barPageTree, mountBar))
	mux.Handle(app.Handler("/raw", rawPageTree, mountRaw))
	mux.Handle(app.Handler("/list", listPageTree, mountList))
	mux.Handle(app.Handler("/list-empty", listPageTree, mountEmptyList))
	mux.Handle(app.Handler("/list-dup", listPageTree, mountDupList))
	mux.Handle(app.Handler("/rows", rowsPageTree, mountRows))
	mux.Handle(app.Handler("/grid", gridPageTree, mountGrid))
	mux.Handle(app.Handler("/cond", condPageTree, mountCond))
	mux.Handle(app.Handler("/cond-edge", condEdgePageTree, mountCondEdge))
	mux.Handle(app.Handler("/cond-attrs", condAttrsPageTree, mountCondAttrs))
	mux.Handle(app.Handler("/users/{dir}", usersPageTree, mountUsers))
	mux.Handle(app.Handler("/twins/{name}", twinsPageTree, mountTwins))
	mux.Handle(app.Handler("/greet", greetPageTree, mountGreeter))
	mux.Handle(app.Handler("/signup", signupPageTree, mountSignup))
	mux.Handle(app.Handler("/signup-on-submit", signupOnSubmitPageTree, mountSignupOnSubmit))
	mux.Handle(app.Handler("/confirmation", confirmationPageTree, mountConfirmation))
	mux.Handle(app.Handler("/assignment", assignmentPageTree, mountAssignment))
	mux.Handle(app.Handler("/groups", groupsPageTree, mountGroups))
	mux.Handle(app.Handler("/groups-preset", groupsPageTree, mountGroupsPreset))
	mux.Handle(app.Handler("/radio-places", radioPlacesPageTree, mountRadioPlaces))
	mux.Handle(app.Handler("/checkbox-places", checkboxPlacesPageTree, mountCheckboxPlaces))
	mux.Handle(app.Handler("/input-events", inputEventsPageTree, mountInputEvents))
	mux.Handle(app.Handler("/chores", choresPageTree, mountChores))
	mux.Handle(app.Handler("/form-value", formValuePageTree, mountFormValue))
	mux.Handle(app.Handler("/escaped-ids", escapedIDsPageTree, mountEscapedIDs))
	mux.Handle(app.Handler("/paths", pathsPageTree, mountPaths))
	mux.Handle(app.Handler("/dev/probe", devProbePageTree, mountDevProbe))
	mux.Handle(app.Handler("/dev/crash", devProbePageTree, mountDevCrash))
	mux.Handle(app.Handler("/dev/join-crash", devProbePageTree, mountDevJoinCrash))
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
