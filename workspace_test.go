package main

import (
	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func splitWorkspace() *model {
	ps := fixture()
	ps[0].width, ps[0].height = 59, 29
	ps[0].current = true
	ps[1].x, ps[1].width, ps[1].height = 60, 39, 14
	ps[1].focused = true
	ps[1].project = "DEMO-7 · test-project"
	third := ps[1]
	third.id, third.number, third.y = "%3", "2", 15
	third.running, third.focused, third.claimed = false, false, true
	third.agent = "Claude"
	third.task = "Audit"
	ps = append(ps[:2], third, ps[2])
	m := newModel(false)
	m.Update(tea.WindowSizeMsg{Width: 153, Height: 30})
	m.Update(snapshot{panes: ps})
	return m
}

func TestWorkspaceDashboardAndMap(t *testing.T) {
	m := splitWorkspace()
	v := ansi.Strip(m.View().Content)
	for _, label := range []string{"1 window  ·  3 panes  ·  2 agents", "50%", "Working now", "Find tests", "DEMO-7 · Test project", "Windows"} {
		if !strings.Contains(v, label) {
			t.Fatal(label, v)
		}
	}
	m.move(1)
	lines := m.windowMap(m.selected(), 55, 20)
	if len(lines) != 11 {
		t.Fatal("missing map")
	}
	for _, line := range lines {
		if l.Width(line) != 55 {
			t.Fatal(line)
		}
	}
	diagram := ansi.Strip(strings.Join(lines, "\n"))
	if !strings.Contains(diagram, "›1 Codex") || !strings.Contains(diagram, "├") || !strings.Contains(diagram, "┬") {
		t.Fatal(diagram)
	}
	if []rune(diagram)[32] != '┬' {
		t.Fatal("wrong split ratio", diagram)
	}
	m.move(4)
	diagram = ansi.Strip(strings.Join(m.windowMap(m.selected(), 55, 20), "\n"))
	if !strings.Contains(diagram, "›2 Claude") {
		t.Fatal(diagram)
	}
	m.ps[0].width = 1
	if len(m.windowMap(m.selected(), 55, 20)) != 0 {
		t.Fatal("expected text fallback")
	}
}

func TestWorkspacePointerAndDensity(t *testing.T) {
	m := splitWorkspace()
	before := m.selected().key
	m.Update(tea.MouseMotionMsg{X: 14, Y: m.bodyY() + 1})
	if m.hoverKey != m.list[1].key || m.selected().key != before {
		t.Fatal("row hover changed focus")
	}
	_, hits := m.navigation(m.innerWidth(), m.counts())
	m.Update(tea.MouseMotionMsg{X: hits[active].start + 4, Y: m.tabsY()})
	if m.hoverTab != active+1 || m.tab != workspace {
		t.Fatal("tab hover changed view")
	}
	m.Update(tea.PasteMsg{Content: "Bui"})
	if m.suggestion() != "lder" {
		t.Fatal(m.suggestion())
	}
	press(m, ctrl(tea.KeyRight))
	if m.cur().input.Value() != "Builder" {
		t.Fatal(m.cur().input.Value())
	}
	m.changeView(active)
	key := m.selected().key
	press(m, ctrl('l'))
	if m.rowHeight() != 1 || m.selected().key != key {
		t.Fatal("compact mode lost selection")
	}
	press(m, ctrl('l'))
	if m.rowHeight() == 1 {
		t.Fatal("did not restore cards")
	}
}

func TestSplitWidths(t *testing.T) {
	m := splitWorkspace()
	for _, w := range []int{32, 65, 80, 99, 100, 119, 120, 153} {
		m.Update(tea.WindowSizeMsg{Width: w, Height: 24})
		m.preview = true
		for i := range m.list {
			m.move(i)
			for _, line := range strings.Split(m.View().Content, "\n") {
				if l.Width(line) != w {
					t.Fatal(w, line)
				}
			}
		}
	}
}

func TestWorkspaceInlineStatus(t *testing.T) {
	m := splitWorkspace()
	m.preview = false
	m.list = []row{
		{key: "first", kind: window, single: true, pane: pane{claimed: true, agent: "Codex", wname: "first"}},
		{key: "second", kind: window, single: true, pane: pane{claimed: true, agent: "Claude", wname: "second"}},
	}
	m.move(0)
	for _, plain := range []bool{false, true} {
		m.plain = plain
		lines := strings.Split(m.View().Content, "\n")
		second := lines[m.bodyY()+1]
		if m.hitRow(1) != 1 || !strings.Contains(ansi.Strip(second), "second") || l.Width(second) != m.w {
			t.Fatal("badges must stay on consecutive rows")
		}
		if strings.Contains(second, ";58;2;") || strings.ContainsAny(ansi.Strip(second), "") || !strings.Contains(ansi.Strip(second), "Claude  ○ Idle") {
			t.Fatalf("unexpected workspace status in %q", second)
		}
	}
}

func TestWindowNumberStyles(t *testing.T) {
	m := newModel(false)
	m.orbitSymbols, m.softCaps, m.plain = true, true, false
	for _, tc := range []struct {
		index   string
		current bool
		want    string
	}{
		{"1", false, " \U000f51d2    "}, {"9", false, " \U000f51da    "},
		{"1", true, softLeft + "\U000f51db " + softRight + "  "}, {"9", true, softLeft + "\U000f51e3 " + softRight + "  "},
		{"0", true, " 0  ● "}, {"10", true, " 10 ● "},
	} {
		got := m.windowNumber(tc.index, tc.current, 2, text, mantle)
		if ansi.Strip(got) != tc.want || l.Width(got) != 6 {
			t.Errorf("window %s got %q", tc.index, ansi.Strip(got))
		}
	}
	m.plain = true
	if got := ansi.Strip(m.windowNumber("3", true, 1, text, mantle)); got != " 3 ● " {
		t.Fatal(got)
	}
}

func TestWorkspaceSessionArrow(t *testing.T) {
	m := splitWorkspace()
	m.plain = false
	m.orbitSymbols = true
	m.move(0)
	line := func() string { return ansi.Strip(m.tree(m.selected(), 80, false, m.columns(80))) }
	title := m.icon(sessionIcon) + m.selected().sname
	if !strings.HasPrefix(line(), " "+title) || !strings.Contains(line(), m.disclosure(false)+" "+quantity(m.selected().count, "window")) {
		t.Fatal("unexpected expanded session prefix", line())
	}
	m.fold(false)
	if !strings.HasPrefix(line(), " "+title) || !strings.Contains(line(), m.disclosure(true)+" "+quantity(m.selected().count, "window")) {
		t.Fatal("collapsed marker must precede the count without moving the title", line())
	}
	for _, w := range []int{28, 80} {
		selected := ansi.Strip(m.tree(m.selected(), w, true, m.columns(w)))
		if l.Width(selected) != w || strings.Contains(selected, "Right to expand") != (w == 80) || strings.Contains(selected, "▎") {
			t.Fatal(selected)
		}
	}
	m.fold(true)
	if strings.Contains(line(), m.disclosure(true)) {
		t.Fatal("session still marked collapsed")
	}
}

func TestSessionPreviewWindowDigits(t *testing.T) {
	m := newModel(false)
	m.ps = []pane{
		{session: "$1", window: "@1", index: "1", wname: "fish"},
		{session: "$1", window: "@2", index: "2", wname: "orbit", current: true},
		{session: "$1", window: "@3", index: "10", wname: "tools"},
	}
	for _, tc := range []struct {
		symbols, plain bool
		a, b           string
	}{
		{true, false, "\U000f51d2  fish", "\U000f51dc  orbit"},
		{false, false, "1 fish", "2 orbit"}, {true, true, "1 fish", "2 orbit"},
	} {
		m.orbitSymbols, m.plain = tc.symbols, tc.plain
		for _, w := range []int{28, 42, 64} {
			lines := m.workspaceDetails(row{kind: session, pane: m.ps[0]}, w, 20)
			grid := ansi.Strip(strings.Join(lines, "\n"))
			for _, label := range []string{tc.a, tc.b, "10 tools"} {
				if !strings.Contains(grid, label) {
					t.Fatalf("%d missing %s in %s", w, label, grid)
				}
			}
			for _, line := range lines {
				if l.Width(line) != w {
					t.Fatalf("grid width %d: %s", w, line)
				}
			}
		}
	}
}
