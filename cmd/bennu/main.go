// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Command bennu writes the Go files for the templates under its paths.
package main

import (
	"log"
	"os"

	"github.com/bilus/bennu/internal/generator"
	"github.com/bilus/bennu/internal/transform"
)

func main() {
	log.SetFlags(0)
	paths := os.Args[1:]
	if len(paths) == 0 {
		paths = []string{"."}
	}
	for _, path := range paths {
		if err := generator.Generate(path, transform.Default()...); err != nil {
			log.Fatalf("bennu: %v", err)
		}
	}
}
