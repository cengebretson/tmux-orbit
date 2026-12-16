package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func queue() []pane {
	var ps []pane
	for i, state := range []string{"done", "review", "blocked", "input", "input", "blocked", "review"} {
		p := pane{id: "%" + string(rune('1'+i)), state: state, agent: "Codex", task: "Prepare release", mark: marker{id: "abc", updated: int64(i)}}
		if i >= 5 {
			p.mark.until = int64(12 - i)
		}
		if i < 2 {
			p.clear = receipt{int64(i + 1), "done", "finished"}
		}
		ps = append(ps, p)
	}
	return append(ps, ps[3], ps[6])
}
func TestInboxOrder(t *testing.T) {
	for tab, want := range map[int]string{pending: "%5%4%3%2%1", snoozed: "%7%6", recent: "%2%1"} {
		var got string
		for _, r := range inboxRows(queue(), tab) {
			got += r.id
		}
		if got != want {
			t.Errorf("%s %s", tabs[tab], got)
		}
	}
}
func TestSelectionGuard(t *testing.T) {
	m := newModel(true)
	ps := queue()
	m.Update(snapshot{panes: ps})
	if m.tab != pending {
		t.Fatal(m.tab)
	}
	r := m.selected()
	m.prompt = &action{r.id, r.mark.id, "snooze", 0}
	ps[4].mark.id = "new"
	m.Update(snapshot{panes: ps})
	if m.prompt != nil || m.notice == "" {
		t.Fatal("stale prompt")
	}
	m.Update(snapshot{panes: fixture()})
	if m.tab != pending || m.cardCount() != 0 {
		t.Fatal("refresh changed tabs")
	}
	m.switchView("tab")
	m.switchView("shift+tab")
	if m.tab != overview {
		t.Fatal(m.tab)
	}
	m.switchView("shift+tab")
	if m.tab != recent {
		t.Fatal(m.tab)
	}
	m.switchView("ctrl+a")
	m.switchView("ctrl+a")
	if m.tab != recent {
		t.Fatal("lost previous inbox")
	}
}
func TestTimeline(t *testing.T) {
	base := "2026-12-14 12:00:"
	events := timeline([]string{
		base + "59  marked  input  source=test  reason=approve  id=abc",
		base + "56  ignored timer abc; kept  input  source=test  reason=approve  id=abc",
		base + "55  marked  input  source=test  reason=approve  id=abc",
		base + "54  marked  input  source=test  reason=other  id=123",
		base + "50  view timer cleared  blocked  source=test  reason=-  id=123",
	})
	if len(events) != 3 || events[0].count != 2 || events[2].label != "Automatically cleared · blocked" {
		t.Fatal(events)
	}
}
func TestInboxLayout(t *testing.T) {
	for _, width := range []int{32, 65, 80, 100, 120, 160} {
		m := newModel(true)
		m.Update(tea.WindowSizeMsg{Width: width, Height: 24})
		m.Update(snapshot{panes: queue()})
		for _, tab := range []int{pending, snoozed, recent} {
			m.tab = tab
			m.rebuild()
			v := m.View().Content
			if !strings.Contains(v, tabs[tab]) && !strings.Contains(v, "Overview") {
				t.Fatal(width, tab)
			}
			for _, line := range strings.Split(v, "\n") {
				if lipgloss.Width(line) != width {
					t.Fatal(width, line)
				}
			}
		}
	}
}

func TestAttentionCLIFromTPM(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PATH", root)
	t.Setenv("TMUX_PLUGIN_MANAGER_PATH", "relative")
	if attentionCLI() != "tmux-attention" {
		t.Fatal("accepted relative plugin root")
	}
	t.Setenv("TMUX_PLUGIN_MANAGER_PATH", root)
	if attentionCLI() != filepath.Join(root, "tmux-attention", "scripts", "tmux-attention") {
		t.Fatal("missing TPM fallback")
	}
	if err := os.WriteFile(filepath.Join(root, "tmux-attention"), []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatal(err)
	}
	if attentionCLI() != "tmux-attention" {
		t.Fatal("PATH should take priority")
	}
}

func TestLinkedSessionSearch(t *testing.T) {
	for _, tc := range []struct {
		name  string
		tab   int
		state string
		until int64
	}{
		{"agents", active, "", 0},
		{"working", pending, "", 0},
		{"request", pending, "input", 0},
		{"reminder", snoozed, "input", 123},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ps := fixture()[1:]
			for i := range ps {
				ps[i].state = tc.state
				ps[i].mark.until = tc.until
			}
			for query, index := range map[string]int{"": 0, "/work": 1, "work": 1, "/tools": 0} {
				got := rows(ps, tc.tab, query, nil)
				if len(got) != 1 || got[0].destination() != ps[index].target() {
					t.Errorf("query %q should select only %s", query, ps[index].target())
				}
			}
		})
	}
}

func TestSnoozeConflict(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	for name, body := range map[string]string{
		"tmux": `echo "%1|abc|$DEADLINE"`,
		"tmux-attention": `[ -z "$DEADLINE" ] || exit 1
echo stale`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	a := action{"%1", "abc", "snooze", 0}
	// A conflicting deadline can arrive before the preflight or during the CLI call.
	for _, deadline := range []string{"123", ""} {
		t.Setenv("DEADLINE", deadline)
		if got := a.run("5")(); got != result("Request changed · snooze cancelled") {
			t.Fatalf("deadline %q: %v", deadline, got)
		}
	}
}

func TestAckPassesExpectedDeadline(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	for name, body := range map[string]string{
		"tmux": `echo "%1|abc|$DEADLINE"`,
		"tmux-attention": `[ "$1" = ack ] && [ "$6" = --expect-until ] && [ "$7" = "${DEADLINE:-0}" ] || exit 1
echo stale`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, until := range []int64{0, 123} {
		t.Setenv("DEADLINE", deadline(until))
		a := action{"%1", "abc", "ack", until}
		if got := a.run("")(); got != result("Request changed · acknowledgement cancelled") {
			t.Errorf("deadline %d: %v", until, got)
		}
	}
}
