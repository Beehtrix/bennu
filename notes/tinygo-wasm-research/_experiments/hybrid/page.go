package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// pagePath is the path of the hybrid page.
const pagePath = "/hybrid"

// hybrid is the server's state of the page.
type hybrid struct {
	Count int
}

func mountHybrid(live.Ctx) (*hybrid, error) {
	return &hybrid{}, nil
}

// Inc increments the server's count.
func (h *hybrid) Inc(lv live.Ctx) { h.Count++ }

// Dec decrements the server's count.
func (h *hybrid) Dec(lv live.Ctx) { h.Count-- }

func hybridComponent(lv live.Ctx, h *hybrid) live.Component {
	return component.Must(component.New(
		hybridPage(lv, h).Render,
		func(context.Context) (*tree.Tree, error) {
			return hybridPageTree(lv, h)
		},
	))
}

// containerID returns the DOM id of a page's container, like live's pageID.
func containerID(path string) string {
	sum := sha256.Sum256([]byte(path))
	return "phx-" + hex.EncodeToString(sum[:4])
}
