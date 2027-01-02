package main

import (
	"strings"

	l "charm.land/lipgloss/v2"
)

type workerStatus int

const (
	workerUnknown workerStatus = iota // no GitHub provider, so no worker to report
	workerOff
	workerRunning
	workerStopped // enabled, but nothing holds the lock
)

func (c pullConfig) workerStatus() workerStatus {
	if c.provider != "github" {
		return workerUnknown
	}
	if c.backgroundServer == "" {
		return workerOff
	}
	socket := branchSocket(c.backgroundServer)
	if socket == "" || !workerLocked(strings.TrimSuffix(socket, ".sock")+".lock") {
		return workerStopped
	}
	return workerRunning
}

// workerBadge drops to an icon when space is short, then disappears.
// Each state has its own shape so it does not depend on color.
func (m *model) workerBadge(space int) string {
	var glyph, label, tone string
	switch m.worker {
	case workerOff:
		glyph, label, tone = "○", "Worker off", muted
	case workerRunning:
		glyph, label, tone = "●", "Worker on", green
	case workerStopped:
		glyph, label, tone = "▲", "Worker stopped", peach
	default:
		return ""
	}
	for _, s := range []string{glyph + " " + label + " ", glyph + " "} {
		if l.Width(s) <= space {
			return paint(s, tone, mantle, false)
		}
	}
	return ""
}
