package fixture

import (
	"testing"
	"time"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
	"github.com/bilus/live-templ/wire"
)

type kpg struct{}

func (kpg) Mount(lv interpreter.Ctx) (any, error) { return mountK(lv) }
func (kpg) View(lv interpreter.Ctx, state any) (*tree.Tree, error) {
	return kpTree(lv, state.(*K))
}
func (kpg) HandleEvent(lv interpreter.Ctx, state any, e component.Event) (any, error) {
	h, ok := state.(*K).DispatchTable()[e.Method.String()]
	if !ok {
		return state, nil
	}
	return state, h(lv, live.Event(e))
}

func toggle(t *testing.T, in *interpreter.Interpreter, name string) (time.Duration, int) {
	t.Helper()
	m, err := component.ParseMethod(name)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	effects, _ := in.Handle(interpreter.NewClientEvent(component.NewEvent(m, map[string]string{"id": "500"})))
	took := time.Since(start)
	change := effects[0].(interpreter.Morph).Change
	if change == nil {
		return took, 0
	}
	diff, err := wire.Diff(change)
	if err != nil {
		t.Fatal(err)
	}
	return took, len(diff)
}

// TestEventCost compares one toggle of one row on a keyed loop and on a stream.
func TestEventCost(t *testing.T) {
	load()
	keyed := interpreter.New(kpg{})
	keyed.Handle(interpreter.Join{PageID: "/k", URL: "http://x/k", ClientURL: "http://x/k"})
	streamed := interpreter.New(pg{})
	streamed.Handle(interpreter.Join{PageID: "/p", URL: "http://x/p", ClientURL: "http://x/p"})
	baseK := heap()
	_ = baseK
	for i := 0; i < 3; i++ {
		tk, nk := toggle(t, keyed, "K:Toggle")
		ts, ns := toggle(t, streamed, "T:Toggle")
		t.Logf("rows %d: keyed loop event %v, diff %d bytes; stream event %v, diff %d bytes", N, tk, nk, ts, ns)
	}
}
