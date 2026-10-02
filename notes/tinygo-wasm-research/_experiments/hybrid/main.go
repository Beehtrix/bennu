// Command hybrid serves a live page with a nested live view in wasm.
package main

import (
	_ "embed"
	"flag"
	"log"
	"net/http"

	"github.com/bilus/live-templ/live"
)

// bootJS is the script with the routing transport.
//
//go:embed boot.js
var bootJS []byte

func main() {
	wasmDir := flag.String("wasm", "", "the directory with counter.wasm and wasm_exec.js")
	addr := flag.String("addr", "127.0.0.1:4020", "the listening address")
	flag.Parse()
	if *wasmDir == "" {
		log.Fatal("hybrid: -wasm is missing")
	}
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler(pagePath, hybridComponent, mountHybrid))
	mux.Handle(app.Assets())
	mux.Handle(app.Socket())
	mux.Handle("GET /{$}", http.RedirectHandler(pagePath, http.StatusFound))
	mux.HandleFunc("GET /wasm/boot.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		// write errors mean the client left
		_, _ = w.Write(bootJS)
	})
	mux.Handle("GET /wasm/", http.StripPrefix("/wasm/", http.FileServer(http.Dir(*wasmDir))))
	log.Printf("hybrid page on http://%s%s", *addr, pagePath)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
