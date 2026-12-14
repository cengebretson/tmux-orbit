package main

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func TestDashboardSpacing(t *testing.T) {
	m := newModel(true)
	m.Update(tea.WindowSizeMsg{Width: 153, Height: 28})
	p := pane{id: "%3", agent: "Codex", state: "input", task: "Fix outcome replay", project: "DEMO-7 · risk-outcome-hardening", sname: "app", wname: "review", running: true, started: 820, mark: marker{updated: 993, reason: "input"}}
	other := pane{id: "%5", agent: "Claude", state: "done", sname: "app", wname: "scripts", mark: marker{updated: 996, reason: "response_ready"}}
	m.Update(snapshot{panes: []pane{p, other}})
	m.now = time.Unix(1000, 0)
	rendered := ansi.Strip(m.View())
	lines := strings.Split(rendered, "\n")
	if len(lines) != 28 {
		t.Fatalf("height %d", len(lines))
	}
	for _, line := range lines {
		if lipgloss.Width(line) != 153 {
			t.Fatalf("width mismatch: %s", line)
		}
	}
	for _, s := range []string{"Turn duration  3m", "DEMO-7 · Risk outcome hardening", "Input required", "Response ready", "╮   ╭", "Details", "7s"} {
		if !strings.Contains(rendered, s) {
			t.Errorf("missing %s", s)
		}
	}
	if strings.Count(rendered, "Fix outcome replay") != 2 || strings.Count(rendered, "7s") != 2 || strings.Contains(rendered, "%3") || strings.Contains(rendered, "Current request") {
		t.Error("inconsistent details")
	}
	if m.rowHeight() != 7 || strings.TrimSpace(strings.Split(lines[13], "│")[1]) != "" {
		t.Error("expected a gap between cards")
	}
	if t.Failed() || testing.Verbose() {
		t.Log("\n" + rendered)
	}
}
func TestCompactAndStatic(t *testing.T) {
	t.Setenv("ORBIT_PLAIN", "1")
	t.Setenv("ORBIT_STATIC", "1")
	m := newModel(true)
	m.Update(snapshot{panes: queue()})
	for _, size := range []tea.WindowSizeMsg{{Width: 32, Height: 8}, {Width: 79, Height: 22}, {Width: 80, Height: 21}, {Width: 80, Height: 22}, {Width: 100, Height: 22}, {Width: 153, Height: 28}} {
		m.Update(size)
		m.preview = true
		m.move(len(m.list) - 1)
		v := ansi.Strip(m.View())
		if strings.ContainsAny(v, "󰚩󰉋") {
			t.Fatal("plain mode has private-use glyphs")
		}
		if strings.Count(v, "\n")+1 != size.Height {
			t.Fatal("wrong height", size)
		}
		for _, line := range strings.Split(v, "\n") {
			if lipgloss.Width(line) != size.Width {
				t.Fatal(size, line)
			}
		}
	}
	a := pane{running: true}
	before, _, _ := m.badge(a)
	m.Update(pulse(m.now.Add(time.Second)))
	after, _, _ := m.badge(a)
	if before != after {
		t.Fatal("static spinner changed")
	}
	m.Update(result("Acknowledged"))
	m.Update(pulse(time.Now().Add(4 * time.Second)))
	if m.notice != "" {
		t.Fatal("notice did not expire")
	}
}
