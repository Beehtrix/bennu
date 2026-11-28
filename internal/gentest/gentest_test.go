package gentest_test

import (
	"testing"

	"github.com/bilus/bennu/internal/generator"
	"github.com/bilus/bennu/internal/gentest"
	"github.com/bilus/bennu/internal/transform"
)

// TestRunDrivesACounterAndComparesAnError checks Run on a counter page: a
// click on a method value and a click with a value change the page, and a
// template with a syntax error gives the generator's error.
func TestRunDrivesACounterAndComparesAnError(t *testing.T) {
	counter := `import "github.com/bilus/bennu"

type Counter struct{ Count int }

func (c *Counter) Inc(lv bennu.Ctx) { c.Count++ }

func (c *Counter) Set(lv bennu.Ctx, count int) { c.Count = count }`
	// The old generator names a file by the path it was given, so it runs
	// from the module's directory to name page.templ alone.
	generate := func(path string) error {
		t.Chdir(path)
		return generator.Generate(".", transform.Default()...)
	}
	gentest.Run(t, generate, []gentest.Case{
		{
			Name:  "a method value increments the count",
			State: counter,
			Templ: `import "github.com/bilus/bennu"

templ page(lv bennu.Ctx, c *Counter) {
	<button id="inc" phx-click={ c.Inc }>+</button>
	<button id="seven" phx-click={ c.Set } phx-value-count="7">7</button>
	<p id="n">{ c.Count }</p>
}`,
			New: "&Counter{}",
			Steps: []gentest.Step{
				gentest.Want("#n", "0"),
				gentest.Click("#inc"),
				gentest.Want("#n", "1"),
				gentest.Click("#seven"),
				gentest.Want("#n", "7"),
			},
		},
		{
			Name:  "a string expression without its closing brace",
			State: counter,
			Templ: `import "github.com/bilus/bennu"

templ page(lv bennu.Ctx, c *Counter) {
	<p>{ c.Count </p>
}`,
			Error: "page.templ: string expression: missing close brace: line 6, col 6",
		},
	})
}
