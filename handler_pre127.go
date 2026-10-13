// Code generated from BOOK.org by make tangle. DO NOT EDIT.

//go:build !go1.27

package bennu

import (
	"fmt"
	"net/http"
	"reflect"

	"github.com/bilus/bennu/internal/tree"
)

// Handler serves a stateful live page at the route pattern: page is the tree
// function the bennu CLI writes for the page's template, mount builds the state.
// The pattern identifies the page in its session tokens, and its hash is the id of
// the container the page renders into, so two pages cannot share one.
// Mount runs on the HTTP GET, again on the WebSocket join, and again on
// every reconnect; tab state lives only as long as the socket.  This is
// the pre-go1.27 form: Go methods could not have type parameters before
// 1.27, so page and mount are typed `any` here and validated by
// reflection when the route is registered (a mispaired call panics at
// startup). page must be a func(bennu.Ctx, *T) (*tree.Tree, error) and
// mount a func(Ctx) (*T, error) for the same T. On Go 1.27+ this method is
// generic and the same call sites are checked by the compiler instead.
func (app App) Handler(pattern string, page any, mount any, options ...Option) (string, http.Handler) {
	pv := reflect.ValueOf(page)
	pt := pv.Type()
	if pt.Kind() != reflect.Func || pt.NumIn() != 2 || pt.In(0) != reflect.TypeFor[Ctx]() || pt.NumOut() != 2 ||
	    pt.Out(0) != reflect.TypeFor[*tree.Tree]() || pt.Out(1) != reflect.TypeFor[error]() || pt.In(1).Kind() != reflect.Pointer {
	    panic(fmt.Sprintf("live: Handler: page must be func(bennu.Ctx, *T) (*tree.Tree, error), got %T", page))
	}
	stateType := pt.In(1) // *T
	
	mv := reflect.ValueOf(mount)
	mt := mv.Type()
	if mt.Kind() != reflect.Func || mt.NumIn() != 1 || mt.In(0) != reflect.TypeFor[Ctx]() ||
	    mt.NumOut() != 2 || mt.Out(0) != stateType || mt.Out(1) != reflect.TypeFor[error]() {
	    panic(fmt.Sprintf("live: Handler: mount must be func(bennu.Ctx) (%s, error) to pair with page, got %T",
	        stateType, mount))
	}
	view := func(lv Ctx, state any) (*tree.Tree, error) {
		out := pv.Call([]reflect.Value{reflect.ValueOf(lv), reflect.ValueOf(state)})
		var err error
		if !out[1].IsNil() {
			err = out[1].Interface().(error)
		}
		return out[0].Interface().(*tree.Tree), err
	}
	mountFn := func(lv Ctx) (any, error) {
		out := mv.Call([]reflect.Value{reflect.ValueOf(lv)})
		var err error
		if !out[1].IsNil() {
			err = out[1].Interface().(error)
		}
		return out[0].Interface(), err
	}
	return newViewHandler(app, pattern, view, mountFn, options)
}
