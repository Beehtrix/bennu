// Code generated from BOOK.org by make tangle. DO NOT EDIT.

//go:build !go1.27

package live

import (
	"fmt"
	"net/http"
	"reflect"

	"github.com/bilus/live-templ/component"
)

// Handler serves a stateful live page under the given id: page maps the state
// struct to its live.Component, mount builds the state. The id names the page
// in its session tokens and roots the ids of everything the page renders, so
// it must be unique within the App and stable across builds. Mount runs on the
// HTTP GET, again on the WebSocket join, and again on every reconnect; tab
// state lives only as long as the socket.
//
// This is the pre-go1.27 form: Go methods could not have type parameters before
// 1.27, so page and mount are typed `any` here and validated by reflection when
// the route is registered (a mispaired call panics at startup). page must be a
// func(*T) Component and mount a func(Ctx) (*T, error) for the same T. On Go
// 1.27+ this method is generic and the same call sites are checked by the
// compiler instead.
func (app App) Handler(id string, page any, mount any, options ...Option) http.Handler {
	pv := reflect.ValueOf(page)
	pt := pv.Type()
	componentType := reflect.TypeFor[component.Component]()
	if pt.Kind() != reflect.Func || pt.NumIn() != 1 || pt.NumOut() != 1 ||
	    pt.Out(0) != componentType || pt.In(0).Kind() != reflect.Pointer {
	    panic(fmt.Sprintf("live: Handler: page must be func(*T) component.Component, got %T", page))
	}
	stateType := pt.In(0) // *T
	
	mv := reflect.ValueOf(mount)
	mt := mv.Type()
	if mt.Kind() != reflect.Func || mt.NumIn() != 1 || mt.In(0) != reflect.TypeFor[Ctx]() ||
	    mt.NumOut() != 2 || mt.Out(0) != stateType || mt.Out(1) != reflect.TypeFor[error]() {
	    panic(fmt.Sprintf("live: Handler: mount must be func(live.Ctx) (%s, error) to pair with page, got %T",
	        stateType, mount))
	}
	pageFn := func(state any) component.Component {
		return pv.Call([]reflect.Value{reflect.ValueOf(state)})[0].Interface().(component.Component)
	}
	mountFn := func(ctx Ctx) (any, error) {
		out := mv.Call([]reflect.Value{reflect.ValueOf(ctx)})
		var err error
		if !out[1].IsNil() {
			err = out[1].Interface().(error)
		}
		return out[0].Interface(), err
	}
	return newPageHandler(app, id, pageFn, mountFn, options)
}
