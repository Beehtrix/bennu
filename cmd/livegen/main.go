// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Command livegen reads a .templ file and writes the two Go files
// implementing its templates.
package main

import (
	"log"
	"os"

	"github.com/bilus/live-templ/generator"
)

func main() {
	log.SetFlags(0)
	for _, path := range os.Args[1:] {
		if err := generator.Generate(path); err != nil {
			log.Fatalf("livegen: %s: %v", path, err)
		}
	}
}
