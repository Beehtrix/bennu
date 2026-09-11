// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package wire_test

import (
	"encoding/json"
	"testing"

	"github.com/bilus/live-templ/message"
	"github.com/bilus/live-templ/tree"
	"github.com/bilus/live-templ/wire"
)

// TestEventReadsTheNameAndValues checks an event frame's payload becomes the
// handler's name and its values as text, a form's string value carries nothing,
// and a payload that is not JSON is an error.
func TestEventReadsTheNameAndValues(t *testing.T) {
	click := wire.Frame{JoinRef: "4", Ref: "12", Topic: "lv:x", Event: "event",
		Payload: json.RawMessage(`{"type":"click","event":"Inc","value":{"n":5,"on":true,"s":"x"}}`)}
	m, err := wire.Event(click)
	if err != nil {
		t.Fatal(err)
	}
	e, ok := m.Msg.(message.ClientEvent)
	if !ok || m.Topic != "lv:x" || m.JoinRef != "4" || m.Ref != "12" || e.Name != "Inc" {
		t.Fatalf("read %+v", m)
	}
	for key, want := range map[string]string{"n": "5", "on": "true", "s": "x"} {
		if got, sent := e.Value(key); !sent || got != want {
			t.Fatalf("value %s = %q, %v; want %q", key, got, sent, want)
		}
	}
	form := wire.Frame{Payload: json.RawMessage(`{"event":"save","value":"a=1"}`)}
	m, err = wire.Event(form)
	if e, ok := m.Msg.(message.ClientEvent); err != nil || !ok || e.Name != "save" {
		t.Fatalf("a form event read as %+v, %v", m, err)
	}
	if _, sent := m.Msg.(message.ClientEvent).Value("a"); sent {
		t.Fatal("a form event carried values")
	}
	if _, err := wire.Event(wire.Frame{Payload: json.RawMessage(`nope`)}); err == nil {
		t.Fatal("a payload that is not JSON passed")
	}
}

// TestFramesTranslateEachEffect checks a render becomes the join's reply with
// the client's version, a morph an event's reply, and a crash the error frame
// with a null ref.
func TestFramesTranslateEachEffect(t *testing.T) {
	join := message.NewMessage("lv:x", "4", "4", message.Join{})
	frames, err := wire.Frames(join.Reply([]message.Effect{message.NewRender(tree.New([]string{"<h1>hi</h1>"}))}))
	if err != nil || len(frames) != 1 {
		t.Fatalf("the join's reply gave %v, %v", frames, err)
	}
	f := frames[0]
	if f.Event != "phx_reply" || f.JoinRef != "4" || f.Ref != "4" || f.Topic != "lv:x" {
		t.Fatalf("join reply envelope %+v", f)
	}
	if want := `{"status":"ok","response":{"rendered":{"s":["<h1>hi</h1>"]},"liveview_version":"1.2.8"}}`; string(f.Payload) != want {
		t.Fatalf("join reply %s, want %s", f.Payload, want)
	}

	old := tree.New([]string{"<p>", "</p>"})
	old.Set(0, tree.Raw("0"))
	next := tree.New([]string{"<p>", "</p>"})
	next.Set(0, tree.Raw("1"))
	d, err := tree.Compare(old, next)
	if err != nil {
		t.Fatal(err)
	}
	click := message.NewMessage("lv:x", "4", "12", message.ClientEvent{})
	frames, err = wire.Frames(click.Reply([]message.Effect{message.NewMorph(d)}))
	if err != nil || len(frames) != 1 {
		t.Fatalf("the event's reply gave %v, %v", frames, err)
	}
	if want := `{"status":"ok","response":{"diff":{"0":"1"}}}`; frames[0].Ref != "12" || string(frames[0].Payload) != want {
		t.Fatalf("event reply %+v, want %s under ref 12", frames[0], want)
	}

	frames, err = wire.Frames(click.Reply([]message.Effect{message.Crash{}}))
	if err != nil || len(frames) != 1 {
		t.Fatalf("the crash gave %v, %v", frames, err)
	}
	if f := frames[0]; f.Event != "phx_error" || f.JoinRef != "4" || f.Ref != "" || f.Topic != "lv:x" {
		t.Fatalf("crash frame %+v, want phx_error with join ref 4 and a null ref", f)
	}
}
