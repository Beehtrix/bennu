// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Command livegen writes the Go files for the templates under its paths.
package main

import (
	"log"
	"os"

	"github.com/bilus/live-templ/generator"
)

func main() {
	log.SetFlags(0)
	paths := os.Args[1:]
	if len(paths) == 0 {
		paths = []string{"."}
	}
	for _, path := range paths {
		if err := generator.GeneratePath(path); err != nil {
			log.Fatalf("livegen: %v", err)
		}
	}
}
