// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package wire_test

import (
	"encoding/json"
	"testing"

	"github.com/bilus/live-templ/internal/scenarios"
	"github.com/bilus/live-templ/wire"
)

// frameCase is a test case of TestFrameRoundTrip: a name and the frame's JSON.
type frameCase struct{ Name, Wire string }

// TestFrameRoundTrip checks decode then encode returns the original bytes.
func TestFrameRoundTrip(t *testing.T) {
	for _, c := range scenarios.Read[frameCase](t, "testdata/scenarios/frames.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			var f wire.Frame
			if err := json.Unmarshal([]byte(c.Wire), &f); err != nil {
				t.Fatal(err)
			}
			out, err := json.Marshal(f)
			if err != nil {
				t.Fatal(err)
			}
			if string(out) != c.Wire {
				t.Fatalf("got %s, want %s", out, c.Wire)
			}
		})
	}
}

// TestHeartbeatRoundTrip checks an empty join_ref stays null on the wire.
func TestHeartbeatRoundTrip(t *testing.T) {
	var f wire.Frame
	if err := json.Unmarshal([]byte(`[null,"12","phoenix","heartbeat",{}]`), &f); err != nil {
		t.Fatal(err)
	}
	if f.JoinRef != "" || f.Ref != "12" || f.Topic != "phoenix" || f.Event != "heartbeat" {
		t.Fatalf("decoded %+v", f)
	}
	out, err := json.Marshal(wire.Reply(f, json.RawMessage(`{}`)))
	if err != nil {
		t.Fatal(err)
	}
	want := `[null,"12","phoenix","phx_reply",{"status":"ok","response":{}}]`
	if string(out) != want {
		t.Fatalf("got %s, want %s", out, want)
	}
}

// TestServerPushHasNullRef checks a push is not marked as a reply.
func TestServerPushHasNullRef(t *testing.T) {
	f := wire.Frame{JoinRef: "4", Topic: "lv:phx-x", Event: "diff",
		Payload: json.RawMessage(`{"0":"1"}`)}
	out, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	want := `["4",null,"lv:phx-x","diff",{"0":"1"}]`
	if string(out) != want {
		t.Fatalf("got %s, want %s", out, want)
	}
}
