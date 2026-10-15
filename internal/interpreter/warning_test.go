// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter_test

import (
	"reflect"
	"testing"

	"github.com/bilus/bennu/internal/effect"
	"github.com/bilus/bennu/internal/event"
	"github.com/bilus/bennu/internal/interpreter"
	"github.com/bilus/bennu/internal/livectx"
	"github.com/bilus/bennu/internal/tree"
)

// warningPage records a warning during mount.
type warningPage struct{}

func (warningPage) Mount(lv livectx.Ctx) (any, error) {
	lv.Warn("low stock", "left", 2)
	return struct{}{}, nil
}

func (warningPage) Render(livectx.Ctx, any) (*tree.Tree, error) {
	return tree.New([]string{"<p>x</p>"}), nil
}

func (warningPage) HandleClientEvent(_ livectx.Ctx, state any, _ event.ClientEvent) (any, error) {
	return state, nil
}

func (warningPage) HandleServerEvent(_ livectx.Ctx, state any, _ event.ServerEvent) (any, error) {
	return state, nil
}

// TestWarnReachesTheEffects checks the contents of the mount's Warn effect.
func TestWarnReachesTheEffects(t *testing.T) {
	effects, _ := interpreter.New(warningPage{}).Handle(event.Join{URL: "/p", ClientURL: "/p"})
	if len(effects) != 2 {
		t.Fatalf("the join returned %d effects, want the render and the warnings", len(effects))
	}
	w, ok := effects[1].(effect.Warn)
	if !ok || len(w.List) != 1 {
		t.Fatalf("the second effect is %#v, want one warning", effects[1])
	}
	if got := w.List[0]; got.Message != "low stock" || !reflect.DeepEqual(got.Attrs, []effect.Attr{effect.NewAttr("left", "2")}) || got.Source == "" {
		t.Fatalf("the warning is %+v", got)
	}
}
