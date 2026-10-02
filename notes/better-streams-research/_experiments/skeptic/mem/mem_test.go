package fixture

import (
	"runtime"
	"testing"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

type pg struct{}

func (pg) Mount(lv interpreter.Ctx) (any, error) { return mountT(lv) }
func (pg) View(lv interpreter.Ctx, state any) (*tree.Tree, error) {
	return pTree(lv, state.(*T))
}
func (pg) HandleEvent(lv interpreter.Ctx, state any, e component.Event) (any, error) {
	h, ok := state.(*T).DispatchTable()[e.Method.String()]
	if !ok {
		return state, nil
	}
	return state, h(lv, live.Event(e))
}

func heap() uint64 {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

// TestTreeKeepsTheLastBatch measures the heap a joined page holds before and after its first event.
func TestTreeKeepsTheLastBatch(t *testing.T) {
	load()
	base := heap()
	in := interpreter.New(pg{})
	effects, _ := in.Handle(interpreter.Join{PageID: "/p", URL: "http://x/p", ClientURL: "http://x/p"})
	rows := len(effects[0].(interpreter.Render).Tree.Dyns)
	_ = rows
	effects = nil
	afterJoin := heap()
	m, err := component.ParseMethod("T:Noop")
	if err != nil {
		t.Fatal(err)
	}
	effects, _ = in.Handle(interpreter.NewClientEvent(component.NewEvent(m, nil)))
	effects = nil
	afterEvent := heap()
	t.Logf("rows inserted by mount: %d", N)
	t.Logf("heap held by the page after the join, above the database: %d KiB", (int64(afterJoin)-int64(base))/1024)
	t.Logf("heap held by the page after the first event, above the database: %d KiB", (int64(afterEvent)-int64(base))/1024)
	runtime.KeepAlive(in)
}
