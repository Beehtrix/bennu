// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package conformance_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"golang.org/x/tools/go/packages"
)

// TestEveryGoroutineStartsThroughSafe rejects go statements outside safe in non-test files.
func TestEveryGoroutineStartsThroughSafe(t *testing.T) {
	pkgs, err := packages.Load(&packages.Config{Mode: packages.NeedName | packages.NeedFiles, Dir: "../.."}, "./...")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, pkg := range pkgs {
		if pkg.PkgPath == "github.com/bilus/live-templ/internal/safe" {
			continue
		}
		for _, name := range pkg.GoFiles {
			f, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			ast.Inspect(f, func(n ast.Node) bool {
				if g, ok := n.(*ast.GoStmt); ok {
					t.Errorf("%s: a go statement outside safe.Go", fset.Position(g.Pos()))
				}
				return true
			})
		}
	}
}
