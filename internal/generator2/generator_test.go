package generator2_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/generator2"
	"github.com/bilus/bennu/internal/gentest"
)

// TestGenerate runs the cases of every YAML file in testdata, one subtest
// per file.
func TestGenerate(t *testing.T) {
	files, err := filepath.Glob("testdata/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("testdata holds no YAML file")
	}
	for _, file := range files {
		t.Run(strings.TrimSuffix(filepath.Base(file), ".yaml"), func(t *testing.T) {
			gentest.RunFile(t, generator2.Generate, file)
		})
	}
}
