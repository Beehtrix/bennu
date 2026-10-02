package exp

import (
	"testing"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
	"github.com/bilus/live-templ/wire"
)

type page struct{}

func (page) Mount(lv interpreter.Ctx) (any, error) { return newT(), nil }
func (page) View(lv interpreter.Ctx, state any) (*tree.Tree, error) {
	return pTree(lv, state.(*T))
}
func (page) HandleEvent(lv interpreter.Ctx, state any, e component.Event) (any, error) {
	h := state.(*T).DispatchTable()[e.Method.String()]
	return state, h(lv, live.Event(e))
}

func click(t *testing.T, in *interpreter.Interpreter, name string, id string) string {
	t.Helper()
	m, err := component.ParseMethod(name)
	if err != nil {
		t.Fatal(err)
	}
	effects, ended := in.Handle(interpreter.NewClientEvent(component.NewEvent(m, map[string]string{"id": id})))
	if ended {
		t.Fatal("the process ended")
	}
	morph := effects[0].(interpreter.Morph)
	if morph.Change == nil {
		return "(no change)"
	}
	diff, err := wire.Diff(morph.Change)
	if err != nil {
		t.Fatal(err)
	}
	return string(diff)
}

// TestIdleStream shows what the client gets after each of the two handlers.
func TestIdleStream(t *testing.T) {
	in := interpreter.New(page{})
	effects, _ := in.Handle(interpreter.Join{PageID: "/p", URL: "http://x/p", ClientURL: "http://x/p"})
	rendered, err := wire.Rendered(effects[0].(interpreter.Render).Tree)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("join: %s", rendered)
	t.Logf("EditQuiet(2): %s", click(t, in, "T:EditQuiet", "2"))
	t.Logf("Edit(2): %s", click(t, in, "T:Edit", "2"))
}
