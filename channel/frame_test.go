// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package channel_test

import (
	"encoding/json"
	"testing"

	"github.com/bilus/live-templ/channel"
)

// TestFrameRoundTrip checks decode then encode returns the original bytes.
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

// TestHeartbeatRoundTrip checks an empty join_ref stays null on the wire.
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

// TestServerPushHasNullRef checks a push is not marked as a reply.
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
