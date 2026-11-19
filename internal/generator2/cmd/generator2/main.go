// Command generator2 writes the Go files of the templ files named by its
// arguments. It reads and type checks each file's whole directory.
package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/bilus/bennu/internal/generator2"
)

func main() {
	log.SetFlags(0)
	byDir := map[string][]string{}
	for _, path := range os.Args[1:] {
		dir := filepath.Dir(path)
		byDir[dir] = append(byDir[dir], path)
	}
	for dir, paths := range byDir {
		if err := generator2.GenerateFiles(dir, paths...); err != nil {
			log.Fatalf("generator2: %v", err)
		}
	}
}
