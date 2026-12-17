package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestStandaloneDetection(t *testing.T) {
	if !standaloneServer(false, []pane{{command: "codex"}}) || standaloneServer(true, nil) {
		t.Fatal("an idle plugin and an untracked command must be distinct")
	}
	for _, p := range []pane{{claimed: true}, {running: true}, {state: "input"}, {events: []event{{at: 1}}}, {clear: receipt{at: 1}}} {
		if standaloneServer(false, []pane{p}) {
			t.Fatal("lost agent data", p)
		}
	}
}

func TestStandaloneNavigation(t *testing.T) {
	ps := []pane{{session: "$1", window: "@1", id: "%1", sname: "tools", wname: "fish", command: "fish"}}
	for _, initial := range []int{workspace, overview, pending} {
		m := newModel(initial == pending)
		if initial == overview {
			m.changeView(overview)
		}
		m.Update(tea.WindowSizeMsg{Width: 155, Height: 34})
		m.Update(snapshot{standalone: true, panes: ps})
		view := ansi.Strip(m.render())
		help := ansi.Strip(strings.Join(m.helpLines(120), "\n"))
		for _, s := range []string{"Overview", "Agents", "History", "@agent", "#state", "Tab View", "Ctrl-T", "Ctrl-G", "0 agents", "Ctrl-E", "Ctrl-Z", "@codex"} {
			if strings.Contains(view+help, s) {
				t.Fatalf("unexpected %s in %s", s, view+help)
			}
		}
		for _, s := range []string{"Workspace", "tools", "Install tmux-attention", "/session"} {
			if !strings.Contains(view, s) {
				t.Fatalf("missing %s in %s", s, view)
			}
		}
		for _, k := range []tea.KeyPressMsg{ctrl('t'), ctrl('a'), ctrl('z'), ctrl('o'), ctrl('g'), ctrl('e'), {Code: tea.KeyF3}, {Code: tea.KeyTab}, {Code: '2', Mod: tea.ModAlt}} {
			press(m, k)
			if m.tab != workspace || m.notice != "" || m.expandedHistory || m.activityRange != 0 {
				t.Fatal(k, m.tab, m.notice)
			}
		}
		m.Update(tea.PasteMsg{Content: "/to"})
		press(m, tea.KeyPressMsg{Code: tea.KeyTab})
		if m.cur().input.Value() != "/tools" {
			t.Fatal("completion", m.cur().input.Value())
		}
		m.Update(snapshot{panes: ps})
		if m.cur().input.Value() != "/tools" || !strings.Contains(ansi.Strip(m.render()), "Agents") {
			t.Fatal("late plugin load lost search or tabs")
		}
		press(m, ctrl('t'))
		if m.tab != active {
			t.Fatal("agent shortcut not restored")
		}
		m.Update(snapshot{standalone: true, panes: ps})
		if m.tab != workspace || m.cur().input.Value() != "/tools" {
			t.Fatal("workspace not restored")
		}
	}
}
