package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func overviewFixture() *model {
	m := newModel(false)
	m.Update(tea.WindowSizeMsg{Width: 153, Height: 28})
	m.Update(tea.KeyPressMsg{Code: '6', Mod: tea.ModAlt})
	ps := fixture()
	ps[0].state = "input"
	ps[0].mark = marker{id: "first", updated: 9990, reason: "Approve changes?"}
	ps[0].events = []event{{at: 9990, kind: "input", label: "Requested input", count: 2, repeats: []int64{9600}}}
	ps[1].started = 9820
	ps[1].project = "DEMO-1 · test-release"
	ps[1].events = []event{{at: 9810, count: 1}}
	ps[2].events = ps[1].events
	done := ps[0]
	done.id, done.state, done.agent, done.wname = "%3", "", "Claude", "checks"
	done.mark = marker{}
	done.clear = receipt{9670, "done", "response_ready"}
	done.events = nil
	done.window = "@3"
	m.now = time.Unix(10000, 0)
	m.Update(snapshot{panes: append(ps, done)})
	return m
}

func TestOverviewSectionSpacing(t *testing.T) {
	m := overviewFixture()
	m.preview = false
	lines := strings.Split(ansi.Strip(m.render()), "\n")
	slots := m.slots()
	if len(slots) != len(m.list) {
		t.Fatal("expected all overview groups to fit")
	}
	for i, slot := range slots {
		boundary := i > 0 && m.list[i].section != m.list[i-1].section
		if slot.gap != boundary {
			t.Fatalf("unexpected gap before row %d", i)
		}
		if boundary && strings.Trim(strings.TrimSpace(lines[m.bodyY()+slot.y-2]), "│┃ ") != "" {
			t.Fatalf("expected a blank line before row %d", i)
		}
	}
	m.compact = true
	if m.listLayout().spaced {
		t.Fatal("compact overview should omit gaps")
	}
}

func TestOverview(t *testing.T) {
	m := overviewFixture()
	v := ansi.Strip(m.View().Content)
	if testing.Verbose() {
		t.Log("\n" + v)
	}
	for _, want := range []string{"Overview", "Needs attention", "Working now", "Recently completed", "Sessions & projects", "3 / 12h", "Approve changes?", "DEMO-1", "3m"} {
		if !strings.Contains(v, want) {
			t.Errorf("missing %s", want)
		}
	}
	if len(m.list) != 5 || m.tab != overview || !m.canManageMarker() {
		t.Fatal("wrong grouping")
	}
	stageSelected(m)
	if m.selected().id != "%2" || m.canManageMarker() {
		t.Fatal("bad advance")
	}
	press(m, ctrl('z'))
	if m.tab != overview || m.selected().id != "%1" {
		t.Fatal("wrong undo view")
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyDown})
	m.Update(snapshot{panes: m.ps})
	if m.selected().id != "%2" {
		t.Fatal("refresh lost selection")
	}
	m.Update(tea.PasteMsg{Content: "workBuilder"})
	if m.selected().session != "$2" || m.selected().id != "%2" {
		t.Fatal("linked search")
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.jump != "$2:@1.%2" {
		t.Fatal(m.jump)
	}
}

func TestOverviewSizing(t *testing.T) {
	m := overviewFixture()
	for _, size := range []tea.WindowSizeMsg{{Width: 32, Height: 8}, {Width: 78, Height: 18}, {Width: 80, Height: 22}, {Width: 119, Height: 22}, {Width: 153, Height: 27}} {
		m.Update(size)
		for i := range m.list {
			m.move(i)
			visible := false
			for _, s := range m.slots() {
				if s.index == i && s.y < m.bodyHeight() && m.hitRow(s.y) == i {
					visible = true
				}
			}
			if !visible {
				t.Fatalf("selection %d invisible at %v", i, size)
			}
			lines := strings.Split(m.View().Content, "\n")
			if len(lines) != size.Height {
				t.Fatal(len(lines))
			}
			for _, line := range lines {
				if l.Width(line) != size.Width {
					t.Fatal(size, l.Width(line))
				}
			}
		}
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyRight})
	if m.tab != workspace || m.selected().key != "$2" {
		t.Fatal("session navigation")
	}
}

func TestOverviewManyRequests(t *testing.T) {
	m := overviewFixture()
	var ps []pane
	for i := range 45 {
		p := m.ps[0]
		p.id = fmt.Sprintf("%%%d", i)
		ps = append(ps, p)
	}
	m.Update(snapshot{panes: ps})
	for i := len(m.list) - 1; i >= 0; i-- {
		m.move(i)
		slots := m.slots()
		if slots[0].index > i || slots[len(slots)-1].index < i {
			t.Fatal("scroll", i)
		}
	}
}

func TestCompletedPaneContext(t *testing.T) {
	p := pane{agent: "Codex", index: "2", wname: "editor", project: "APP-23 · fix-search", task: "Verify search filters", clear: receipt{100, "done", "response_ready"}}
	m := smartFixture()
	r := row{pane: p, kind: leaf, section: completed, key: "sample"}
	m.list = []row{r}
	for _, plain := range []bool{false, true} {
		m.plain, m.orbitSymbols = plain, true
		for _, width := range []int{32, 46, 84} {
			line := m.overviewLine(r, width, true, m.columns(width))
			if l.Width(line) != width {
				t.Fatal(width, l.Width(line))
			}
			if width == 84 {
				s := ansi.Strip(line)
				if !strings.Contains(s, "editor") || !strings.Contains(s, "APP-23 · Verify search filters") || strings.Contains(s, "Response ready") {
					t.Fatal(s)
				}
				t.Log(s)
			}
		}
	}
	p.clear.reason = "Fixed three regressions"
	if got := completionContext(p); got != "APP-23 · Fixed three regressions" {
		t.Fatal(got)
	}
	p.clear.reason = "response_ready"
	p.started = 101
	if got := completionContext(p); got != "Response ready" {
		t.Fatal("newer task leaked", got)
	}
	p.state = "done"
	p.mark.reason = "task_complete"
	if got := completionContext(p); got != "APP-23 · Verify search filters" {
		t.Fatal(got)
	}
	if got := completionContext(pane{clear: receipt{100, "done", "command_finished"}}); got != "Command finished" {
		t.Fatal(got)
	}
}
