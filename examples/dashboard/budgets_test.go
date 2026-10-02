// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"os"
	"runtime"
	"strconv"
	"testing"

	"gopkg.in/yaml.v3"
)

// TestDashboardBudgets requires each render path to stay within its allocation budget.
func TestDashboardBudgets(t *testing.T) {
	type testCase struct{ Path, Issues, Allocs, Bytes string }
	for _, c := range readCases[testCase](t, "testdata/testcases/budgets.yaml") {
		t.Run(c.Path, func(t *testing.T) {
			issues, allocs, bytes := atoi(t, c.Issues), atoi(t, c.Allocs), atoi(t, c.Bytes)
			gotAllocs, gotBytes := measure(renderPath(t, c.Path, newDashboard(issues)))
			if gotAllocs > float64(allocs) || gotBytes > float64(bytes) {
				t.Errorf("%s at %d issues: %.0f allocations and %.0f bytes, over the budget of %d and %d",
					c.Path, issues, gotAllocs, gotBytes, allocs, bytes)
			}
		})
	}
}

// TestDashboardScales requires each render path's allocations to grow linearly with the issues.
func TestDashboardScales(t *testing.T) {
	for _, path := range []string{"tree", "join", "event"} {
		small, _ := measure(renderPath(t, path, newDashboard(100)))
		large, _ := measure(renderPath(t, path, newDashboard(400)))
		if large > 4.2*small {
			t.Errorf("%s: %.0f allocations at 400 issues, %.1f times those at 100", path, large, large/small)
		}
	}
}

// measure returns a run's average allocations and bytes over twenty runs, after a warm-up.
func measure(run func()) (allocs, bytes float64) {
	const runs = 20
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	run()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for range runs {
		run()
	}
	runtime.ReadMemStats(&after)
	return float64(after.Mallocs-before.Mallocs) / runs, float64(after.TotalAlloc-before.TotalAlloc) / runs
}

// readCases returns the test cases of a YAML file written by the tangle.
func readCases[T any](t *testing.T, path string) []T {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []T
	if err := yaml.Unmarshal(src, &cases); err != nil {
		t.Fatal(err)
	}
	return cases
}

// atoi returns the integer of a table cell.
func atoi(t *testing.T, cell string) int {
	t.Helper()
	n, err := strconv.Atoi(cell)
	if err != nil {
		t.Fatal(err)
	}
	return n
}
