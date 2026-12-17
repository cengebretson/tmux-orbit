package main

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestDashboardSpacing(t *testing.T) {
	m := newModel(true)
	m.Update(tea.WindowSizeMsg{Width: 153, Height: 28})
	p := pane{id: "%3", agent: "Codex", state: "input", task: "Fix outcome replay", project: "DEMO-7 · risk-outcome-hardening", sname: "app", wname: "review", running: true, started: 820, mark: marker{updated: 993, reason: "input"}}
	other := pane{id: "%5", agent: "Claude", state: "done", sname: "app", wname: "scripts", mark: marker{updated: 996, reason: "response_ready"}}
	m.Update(snapshot{panes: []pane{p, other}})
	m.now = time.Unix(1000, 0)
	rendered := ansi.Strip(m.View().Content)
	lines := strings.Split(rendered, "\n")
	if len(lines) != 28 {
		t.Fatalf("height %d", len(lines))
	}
	for _, line := range lines {
		if lipgloss.Width(line) != 153 {
			t.Fatalf("width mismatch: %s", line)
		}
	}
	if strings.Contains(rendered, "Input required") || m.columns(m.leftWidth()).status != lipgloss.Width(m.icons.input+" Input") {
		t.Fatal("input badge did not reclaim the status column", rendered)
	}
	for _, s := range []string{"Turn duration  3m", "DEMO-7 · Risk outcome hardening", "Input", "Response ready", "╮   ╭", "7s"} {
		if !strings.Contains(rendered, s) {
			t.Errorf("missing %s", s)
		}
	}
	if strings.Count(rendered, "Fix outcome replay") != 2 || strings.Count(rendered, "7s") != 2 || strings.Contains(rendered, "%3") || strings.Contains(rendered, "Current request") {
		t.Error("inconsistent details")
	}
	if m.rowHeight() != 6 || strings.TrimSpace(strings.Split(lines[m.bodyY()+5], "│")[1]) != "" {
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
		v := ansi.Strip(m.View().Content)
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

func TestOrbitMotionAndUndo(t *testing.T) {
	m := dashboard()
	m.static = false
	p := m.selected().pane
	if m.pulsing(p) {
		t.Fatal("pulse started in wrong phase")
	}
	before := ansi.Strip(m.View().Content)
	m.frame = 4
	if !m.pulsing(p) || ansi.Strip(m.View().Content) == before {
		t.Fatal("missing fresh pulse or orbit motion")
	}
	m.now = m.now.Add(2 * time.Second)
	if m.pulsing(p) {
		t.Fatal("pulse persisted past twelve seconds")
	}
	stageSelected(m)
	m.now = m.queued[0].due.Add(-2 * time.Second)
	if !strings.Contains(ansi.Strip(m.View().Content), "━━━━┄┄┄┄┄┄") {
		t.Fatal("wrong undo progress")
	}
	m.static = true
	before = ansi.Strip(m.View().Content)
	m.frame = 0
	if strings.Contains(before, "┄") || !strings.Contains(before, "Undo ack (2s)") || before != ansi.Strip(m.View().Content) {
		t.Fatal("static mode changed")
	}
}

func TestOrbitEmptyAndLongDetails(t *testing.T) {
	m := dashboard()
	m.Update(snapshot{})
	empty := ansi.Strip(m.View().Content)
	if !strings.Contains(empty, "All caught up") || strings.Contains(empty, "No selection") || strings.Contains(empty, "0 snoozed") {
		t.Fatal("empty inbox should fill popup")
	}
	ps := queue()
	ps[4].mark.reason = strings.Repeat("Check 文 ", 16) + "now?"
	ps[4].path = "/" + strings.Repeat("worktree/", 18)
	m.Update(snapshot{panes: ps})
	if !strings.Contains(ansi.Strip(m.View().Content), "▎ Check") && !strings.Contains(ansi.Strip(m.View().Content), "▎  Check") {
		t.Fatal("question missing")
	}
	for _, plain := range []bool{false, true} {
		m.plain = plain
		for _, w := range []int{32, 79, 80, 94, 100, 120, 153} {
			m.Update(tea.WindowSizeMsg{Width: w, Height: 28})
			m.preview = true
			view := ansi.Strip(m.View().Content)
			if plain && strings.ContainsAny(view, "󰀪󰄬󰈈") {
				t.Fatal("private glyph in plain mode")
			}
			for _, line := range strings.Split(view, "\n") {
				if lipgloss.Width(line) != w {
					t.Fatalf("expected %d cells, got %d: %s", w, lipgloss.Width(line), line)
				}
			}
		}
	}
}

func TestSelectedCardOutline(t *testing.T) {
	m := dashboard()
	m.preview = false
	m.compact = false
	m.plain = false
	m.changeView(active)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 22})
	m.list = nil
	for _, name := range []string{"one", "two", "three", "four"} {
		m.list = append(m.list, row{kind: leaf, key: name, pane: pane{agent: "Codex", task: name, claimed: true}})
	}
	m.move(0)
	w := m.leftWidth()
	card := func(on bool) []string {
		lines := m.card(m.list[0], w, on, m.columns(w))
		for i, line := range lines {
			lines[i] = ansi.Strip(line)
			if lipgloss.Width(line) != w || strings.ContainsAny(lines[i], "▌") {
				t.Fatal("overlapping decoration or width mismatch", lines[i])
			}
		}
		return lines
	}
	selected, normal := card(true), card(false)
	if len(selected) != 4 || !strings.HasPrefix(selected[0], "╭─") || !strings.Contains(selected[0], "○ Idle") || !strings.HasPrefix(selected[1], "│ › one") || !strings.HasPrefix(normal[1], "│   one") || !strings.HasPrefix(selected[2], "╰─") || m.hitRow(3) != -1 || m.hitRow(4) != 1 {
		t.Fatal(selected)
	}
	m.list[0].task = strings.Repeat("界", 60)
	if lines := card(true); !strings.Contains(lines[2], "界") || m.hitRow(3) != 0 {
		t.Fatal(lines)
	}
}

func TestWorkingSpinnerWidth(t *testing.T) {
	m := newModel(false)
	m.static = false
	m.plain = false
	for i, want := range []string{"✧", "✦", "✶", "✦"} {
		m.now = time.UnixMilli(int64(i) * 200)
		label, _, _ := m.badge(pane{running: true})
		if lipgloss.Width(label) != lipgloss.Width("● Working") || label != want+" Working" {
			t.Fatal(label)
		}
	}
	m.icons = parseIcons("?\t!\tR\tD\tI\tS\tW\ton\t#{A/2:a,b}\t")
	if m.workingGlyph() != "b" {
		t.Fatal(m.icons)
	}
	m.static = true
	if m.workingGlyph() != "W" {
		t.Fatal(m.icons)
	}
	for state, want := range map[string]string{"input": "?", "review": "R", "blocked": "!", "done": "D", "": "I"} {
		label, _, _ := m.badge(pane{state: state})
		if !strings.HasPrefix(label, want+" ") {
			t.Fatal(label)
		}
	}

}
