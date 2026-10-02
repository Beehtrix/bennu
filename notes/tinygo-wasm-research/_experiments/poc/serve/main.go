// Command serve serves a directory over HTTP, for the wasm counter page.
package main

import (
	"flag"
	"log"
	"net/http"
)

func main() {
	dir := flag.String("dir", ".", "the served directory")
	addr := flag.String("addr", "127.0.0.1:8090", "the listening address")
	flag.Parse()
	log.Printf("serving %s on http://%s", *dir, *addr)
	log.Fatal(http.ListenAndServe(*addr, http.FileServer(http.Dir(*dir))))
}
