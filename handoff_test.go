package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func agentRecord(owner, claim string) string {
	f := make([]string, len(fields))
	f[0], f[1], f[2] = "$0", "@4", "%7"
	f[3], f[4], f[7], f[13] = "work", "app", "codex", owner
	f[30], f[31] = "1", "1"
	f[slices.Index(fields, "@agent_pane_claim_id")] = claim
	return strings.Join(f, "\t")
}

func TestAgentHandoff(t *testing.T) {
	for _, tc := range []struct{ name, owner, oldClaim, newClaim string }{
		{"legacy owner", "codex-second", "", ""},
		{"reused owner", "codex-first", "abc", "def"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newModel(true)
			m.Update(snapshot{panes: parse(agentRecord("codex-first", tc.oldClaim))})
			m.changeView(active)
			m.openAction("ctrl+x")
			if m.overlay == nil {
				t.Fatal("expected kill confirmation")
			}
			m.preview, m.terminal, m.capture, m.offset = true, true, "previous agent", 3
			m.Update(snapshot{panes: parse(agentRecord(tc.owner, tc.newClaim))})
			if m.overlay != nil || m.busy {
				t.Fatal("kill confirmation survived handoff")
			}
			if m.capture != "" || m.offset != 0 || !m.capturing {
				t.Fatal("capture did not restart")
			}
		})
	}
}

func TestWindowMembershipDuringSearch(t *testing.T) {
	m := newModel(false)
	ps := fixture()[:2]
	for i := range ps {
		ps[i].panes = 2
	}
	m.cur().input.SetValue("fish")
	m.Update(snapshot{panes: ps})
	m.move(1)
	m.openAction("ctrl+x")
	if m.overlay == nil || m.selected().kind != window {
		t.Fatal("expected window confirmation")
	}
	next := []pane{ps[1], ps[0]}
	m.Update(snapshot{panes: next})
	if m.overlay == nil {
		t.Fatal("reordering changed membership")
	}
	replaced := slices.Clone(next)
	replaced[0].id = "%99"
	m.Update(snapshot{panes: replaced})
	if m.overlay != nil {
		t.Fatal("hidden pane replacement did not cancel kill")
	}
}

func TestActiveSplitHandoffRestartsPreview(t *testing.T) {
	m := newModel(false)
	ps := fixture()[:2]
	ps[1].focused = true
	m.Update(snapshot{panes: ps})
	m.move(1)
	m.preview, m.terminal, m.capture, m.offset = true, true, "previous agent", 3
	next := slices.Clone(ps)
	next[1].ownership = ownershipID{1}
	m.Update(snapshot{panes: next})
	if m.capture != "" || m.offset != 0 || !m.capturing {
		t.Fatal("preview retained previous active split owner")
	}
}

func TestKillRechecksOwnershipAtDispatch(t *testing.T) {
	m := newModel(true)
	m.Update(snapshot{panes: parse(agentRecord("codex-first", "abc"))})
	m.changeView(active)
	m.openAction("ctrl+x")
	// The owner changes after the last refresh but before confirmation.
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("FRESH_PANE", agentRecord("codex-first", "def"))
	script := `#!/bin/sh
case "$1" in
 display-message) echo ;;
 list-panes) echo "$FRESH_PANE" ;;
 *) exit 1 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "tmux"), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	if got := m.overlay.execute(active, ""); got != "Target changed · action cancelled" {
		t.Fatal(got)
	}
}
