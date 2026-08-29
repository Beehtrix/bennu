// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package native_test

import (
	"io"
	"log"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bilus/live-templ/live/backend/native"
)

// TestClosuresRunInOrderAndAlone is the promise the whole seam exists for: a
// page's state has no locking, so two closures overlapping would corrupt it
// silently.
func TestClosuresRunInOrderAndAlone(t *testing.T) {
	b := native.New()
	defer b.Close()
	e := b.NewExecutor()
	defer e.Close()

	const n = 200
	var inFlight atomic.Int32
	var overlapped atomic.Bool
	order := make([]int, 0, n)
	done := make(chan struct{})

	for i := range n {
		e.Do(func() {
			if inFlight.Add(1) != 1 {
				overlapped.Store(true)
			}
			order = append(order, i)
			inFlight.Add(-1)
			if len(order) == n {
				close(done)
			}
		})
	}

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the executor never drained its queue")
	}
	if overlapped.Load() {
		t.Error("two closures ran at the same time")
	}
	for i, got := range order {
		if got != i {
			t.Fatalf("closure %d ran at position %d", got, i)
		}
	}
}

// TestDoDoesNotWaitForTheClosure guards the socket's read loop: an event handler
// that takes a second must not stall the goroutine reading the next frame.
func TestDoDoesNotWaitForTheClosure(t *testing.T) {
	b := native.New()
	defer b.Close()
	e := b.NewExecutor()
	defer e.Close()

	release := make(chan struct{})
	running := make(chan struct{})
	e.Do(func() {
		close(running)
		<-release
	})
	<-running

	returned := make(chan struct{})
	go func() {
		e.Do(func() {})
		close(returned)
	}()
	select {
	case <-returned:
	case <-time.After(time.Second):
		t.Fatal("Do blocked while an earlier closure was still running")
	}
	close(release)
}

// TestDoAfterCloseDoesNothing is what lets a disconnect be abrupt: the socket
// closes the executor and stops caring, and a frame already in flight cannot
// resurrect the page.
func TestDoAfterCloseDoesNothing(t *testing.T) {
	b := native.New()
	defer b.Close()
	e := b.NewExecutor()

	e.Close()
	e.Do(func() { t.Error("a closure ran after Close") })
	time.Sleep(50 * time.Millisecond)
}

// TestCloseIsIdempotent covers the ordinary shape of a teardown path, where a
// deferred Close meets an explicit one.
func TestCloseIsIdempotent(t *testing.T) {
	b := native.New()
	e := b.NewExecutor()
	e.Close()
	e.Close()
	if err := b.Close(); err != nil {
		t.Fatalf("first backend Close: %v", err)
	}
	if err := b.Close(); err != nil {
		t.Fatalf("second backend Close: %v", err)
	}
}

// TestCloseFromInsideRunningClosure covers the case the contract does not
// mention and this implementation can still deadlock on: a handler that ends the
// page closes the executor from the drain goroutine itself, while other
// goroutines are enqueueing against a full queue.
func TestCloseFromInsideRunningClosure(t *testing.T) {
	b := native.New()
	defer b.Close()
	e := b.NewExecutor()

	stop := make(chan struct{})
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
					e.Do(func() {})
				}
			}
		}()
	}

	closed := make(chan struct{})
	e.Do(func() {
		e.Close()
		close(closed)
	})
	select {
	case <-closed:
	case <-time.After(2 * time.Second):
		t.Fatal("Close from inside a running closure deadlocked")
	}

	close(stop)
	wg.Wait()

	e.Do(func() { t.Error("a closure ran after Close") })
	e.Close()
	time.Sleep(50 * time.Millisecond)
}

// TestAPanickingClosureDoesNotStopTheExecutor is what =contain= is for: without
// the recover, one bad handler would unwind the drain goroutine and take the
// process with it, and every later closure on that page would be lost.
func TestAPanickingClosureDoesNotStopTheExecutor(t *testing.T) {
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	b := native.New()
	defer b.Close()
	e := b.NewExecutor()
	defer e.Close()

	e.Do(func() { panic("boom") })

	ran := make(chan struct{})
	e.Do(func() { close(ran) })
	select {
	case <-ran:
	case <-time.After(2 * time.Second):
		t.Fatal("the executor stopped after a closure panicked")
	}
}
