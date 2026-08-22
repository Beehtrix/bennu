// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package channel_test

import (
	"encoding/json"
	"testing"

	"github.com/bilus/live-templ/channel"
)

// TestFrameRoundTrip requires decoding and encoding to return the original bytes.
// The client and the server exchange frames in both directions, so a codec that
// loses a slot, or fills an empty one, breaks a conversation that looked fine in
// one direction.
func TestFrameRoundTrip(t *testing.T) {
	tests := []struct {
		name string
		wire string
	}{
		{"join", `["4","4","lv:phx-a","phx_join",{"url":"http://x/hello"}]`},
		{"heartbeat", `[null,"12","phoenix","heartbeat",{}]`},
		{"reply", `["4","4","lv:phx-a","phx_reply",{"status":"ok","response":{}}]`},
		{"server push", `["4",null,"lv:phx-a","diff",{"0":"1"}]`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var f channel.Frame
			if err := json.Unmarshal([]byte(tc.wire), &f); err != nil {
				t.Fatal(err)
			}
			out, err := json.Marshal(f)
			if err != nil {
				t.Fatal(err)
			}
			if string(out) != tc.wire {
				t.Fatalf("got %s, want %s", out, tc.wire)
			}
		})
	}
}

// TestHeartbeatRoundTrip checks that an empty join_ref is a null on the wire in
// both directions. The client reads frame slots by position, and an empty string
// is not a null.
func TestHeartbeatRoundTrip(t *testing.T) {
	var f channel.Frame
	if err := json.Unmarshal([]byte(`[null,"12","phoenix","heartbeat",{}]`), &f); err != nil {
		t.Fatal(err)
	}
	if f.JoinRef != "" || f.Ref != "12" || f.Topic != "phoenix" || f.Event != "heartbeat" {
		t.Fatalf("decoded %+v", f)
	}
	out, err := json.Marshal(channel.Reply(f, json.RawMessage(`{}`)))
	if err != nil {
		t.Fatal(err)
	}
	want := `[null,"12","phoenix","phx_reply",{"status":"ok","response":{}}]`
	if string(out) != want {
		t.Fatalf("got %s, want %s", out, want)
	}
}

// TestServerPushHasNullRef requires a server-initiated frame to encode a join_ref
// and a null ref. The client reads frame slots by position, and the null ref
// marks the frame as a push rather than a reply.
func TestServerPushHasNullRef(t *testing.T) {
	f := channel.Frame{JoinRef: "4", Topic: "lv:phx-x", Event: "diff",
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
