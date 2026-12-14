package main

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func dashboard() *model {
	m := newModel(true)
	m.Update(tea.WindowSizeMsg{Width: 153, Height: 28})
	p := pane{id: "%1", agent: "Codex", task: "Verify changes", state: "done", path: "/work/example", mark: marker{id: "a", updated: 990, reason: "response_ready"}, events: []event{{at: 990, label: "Task completed", count: 1}}}
	q := pane{id: "%2", agent: "Claude", task: "Review tests", running: true, started: 900}
	m.Update(snapshot{panes: []pane{p, q}})
	m.repo = repository{root: "example", branch: "main"}
	m.capture = "first\nsecond\nlast"
	m.now = time.Unix(1000, 0)
	return m
}
func TestCompactTimeline(t *testing.T) {
	m := dashboard()
	view := ansi.Strip(m.View())
	for _, s := range []string{"Inbox 1", "Currently working", "Review tests", "Task completed", "example  ·  main", "last"} {
		if !strings.Contains(view, s) {
			t.Errorf("missing %s", s)
		}
	}
	if strings.Count(view, "Verify changes") != 2 || len(m.list) != 1 {
		t.Fatal("wrong selection or duplicate rows")
	}
	m.noSnippet = true
	if strings.Contains(ansi.Strip(m.View()), "last") {
		t.Fatal("snippet disabled")
	}
	if t.Failed() || testing.Verbose() {
		t.Log("\n" + view)
	}
}
func TestMouseTargets(t *testing.T) {
	m := dashboard()
	click := func(x, y int) {
		m.Update(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	}
	_, hits := m.navigation(m.innerWidth(), m.counts())
	click(hits[active].start+4, 2)
	if m.tab != active {
		t.Fatal("tab click")
	}
	m.Update(snapshot{panes: fixture()})
	m.Update(snapshot{panes: append(fixture(), pane{id: "%9", claimed: true, agent: "Claude"})})
	click(8, 7+m.rowHeight())
	if m.selected().id != "%9" {
		t.Fatal("second card")
	}
	m.openAction("ctrl+x")
	click(8, 7)
	if m.selected().id != "%9" {
		t.Fatal("clicked through confirmation")
	}
	press(m, tea.KeyEsc)
	m.capture = strings.Repeat("example\n", 50)
	m.terminal = true
	if !strings.Contains(ansi.Strip(m.View()), "PgUp") {
		t.Fatal("no scroll hint")
	}
	m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelUp, X: 140, Y: 14})
	if m.offset == 0 {
		t.Fatal("wheel did not scroll")
	}
}
func TestFocusModes(t *testing.T) {
	m := dashboard()
	press(m, tea.KeySpace)
	if m.leftWidth() != 0 || m.terminal {
		t.Fatal("space did not expand")
	}
	press(m, tea.KeyEsc)
	press(m, tea.KeyCtrlF)
	if m.leftWidth() != 0 || !m.terminal {
		t.Fatal("terminal did not expand")
	}
	press(m, tea.KeyCtrlF)
	if m.leftWidth() == 0 || m.terminal {
		t.Fatal("split not restored")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Alt: true, Runes: []rune("3")})
	if m.tab != active {
		t.Fatal("view shortcut")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("DEMO-1")})
	press(m, tea.KeySpace)
	if m.cur().query != "DEMO-1 " {
		t.Fatal(m.cur().query)
	}
}
func TestPinnedOrder(t *testing.T) {
	ps := fixture()
	ps[0].claimed = true
	ps[0].favorite = true
	if agents(ps)[0].id != ps[0].id {
		t.Fatal("favorite should sort first")
	}
}
