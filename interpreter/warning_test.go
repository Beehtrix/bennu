// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter_test

import (
	"reflect"
	"testing"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/tree"
)

// warningPage records a warning during mount.
type warningPage struct{}

func (warningPage) Mount(lv interpreter.Ctx) (any, error) {
	lv.Warn("low stock", "left", 2)
	return struct{}{}, nil
}

func (warningPage) Render(interpreter.Ctx, any) (*tree.Tree, error) {
	return tree.New([]string{"<p>x</p>"}), nil
}

func (warningPage) HandleClientEvent(_ interpreter.Ctx, state any, _ component.Event) (any, error) {
	return state, nil
}

func (warningPage) HandleServerEvent(_ interpreter.Ctx, state any, _ interpreter.ServerEvent) (any, error) {
	return state, nil
}

// TestWarnReachesTheEffects checks the destination and contents of the mount's warning Cast.
func TestWarnReachesTheEffects(t *testing.T) {
	effects, _ := interpreter.New(warningPage{}, interpreter.WithWarningsTo("dev")).Handle(interpreter.Join{URL: "/p", ClientURL: "/p"})
	if len(effects) != 2 {
		t.Fatalf("the join returned %d effects, want the render and the warnings", len(effects))
	}
	c, ok := effects[1].(interpreter.Cast)
	w, isWarnings := c.Payload.(interpreter.Warnings)
	if !ok || c.To != "dev" || !isWarnings || len(w.List) != 1 {
		t.Fatalf("the second effect is %#v, want one warning sent to dev", effects[1])
	}
	if got := w.List[0]; got.Message != "low stock" || !reflect.DeepEqual(got.Attrs, [][2]string{{"left", "2"}}) || got.Source == "" {
		t.Fatalf("the warning is %+v", got)
	}
}
