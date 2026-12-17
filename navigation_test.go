package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestOrbitNavigation(t *testing.T) {
	m := overviewFixture()

	for _, tab := range []int{overview, workspace, active, recent, overview} {
		if m.tab != tab {
			t.Fatalf("want %d got %d", tab, m.tab)
		}
		lines := strings.Split(ansi.Strip(m.View().Content), "\n")
		if strings.Contains(lines[1], "tools") || strings.Contains(lines[1], "0 idle") || !strings.Contains(lines[m.tabsY()], "3 / 12h") || strings.Contains(lines[m.tabsY()], "Inbox") {
			t.Fatal(lines[:4])
		}
		m.switchView("tab")
	}
	m.Update(snapshot{panes: queue()})
	press(m, tea.KeyPressMsg{Code: '2', Mod: tea.ModAlt})
	press(m, tea.KeyPressMsg{Code: '4', Mod: tea.ModAlt})
	if m.selected().id != "%5" {
		t.Fatal("Alt-4 changed selection")
	}
	for i, r := range m.list {
		if r.section == reminders {
			m.move(i)
			break
		}
	}
	if m.selected().id != "%7" || !m.canManageMarker() || m.totals[reminders] != 2 {
		t.Fatal("missing reminder")
	}
	actions := ""
	for _, item := range m.choices() {
		actions += item.title
	}
	if !strings.Contains(actions, "Resume") || strings.Contains(actions, "Snooze") {
		t.Fatal(actions)
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyLeft})
	if !m.list[m.cur().index].folded || m.canManageMarker() || m.selected().key != "" {
		t.Fatal("collapsed group targeted a pane")
	}
	m.Update(snapshot{panes: queue()})
	press(m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.selected().id != "%7" || m.jump != "" {
		t.Fatal("Enter should expand")
	}
	press(m, tea.KeyPressMsg{Code: '2', Mod: tea.ModAlt})
	if m.selected().id != "%5" {
		t.Fatal("request shortcut")
	}
	click := func() { m.Update(tea.MouseClickMsg{X: 8, Y: m.bodyY(), Button: tea.MouseLeft}) }
	click()
	if !m.folded[attention] {
		t.Fatal("did not fold")
	}
	click()
	if m.folded[attention] {
		t.Fatal("did not expand")
	}
}

func TestHeaderCounters(t *testing.T) {
	m := overviewFixture()
	m.Update(snapshot{panes: append(m.ps, pane{id: "%88", agent: "Claude", claimed: true})})
	for _, name := range []string{"idle", "waiting", "working"} {
		line := strings.Split(ansi.Strip(m.View().Content), "\n")[1]
		before, _, ok := strings.Cut(line, name)
		if !ok {
			t.Fatal(line)
		}
		m.Update(tea.MouseClickMsg{X: l.Width(before), Y: 1, Button: tea.MouseLeft})
		if map[string]string{"idle": "%88", "waiting": "%1", "working": "%2"}[name] != m.selected().id {
			t.Fatal(name, m.selected().id)
		}
	}
}

func TestDisclosureMarkers(t *testing.T) {
	m := overviewFixture()
	for _, folded := range []bool{false, true} {
		m.toggleSection(0, folded)
		marker := disclosure(folded)
		if l.Width(marker) != 1 || !strings.Contains(ansi.Strip(m.overviewHeading(0, 60)), marker+" Needs attention") {
			t.Fatal("overview disclosure", marker)
		}
		r := row{kind: window, key: "@1", count: 2, pane: pane{wname: "tools"}}
		m.closed[r.key] = folded
		if line := ansi.Strip(m.tree(r, 60, true, m.columns(60))); !strings.Contains(line, marker+" 2 panes") || l.Width(line) != 60 {
			t.Fatal(line)
		}
	}
}

func TestResponsiveActivityHeader(t *testing.T) {
	m := overviewFixture()

	for _, width := range []int{100, 145, 146, 153, 170} {
		m.Update(tea.WindowSizeMsg{Width: width, Height: 32})
		lines := strings.Split(ansi.Strip(m.View().Content), "\n")
		y := 2
		if width >= 146 {
			y = 1
		}
		if len(lines) != 32 || m.tabsY() != y || !strings.Contains(lines[y], "History") || !strings.Contains(lines[1], "ORBIT") || !strings.Contains(lines[1], "working") || l.Width(lines[y]) != width {
			t.Fatal(width, lines[:4])
		}
		_, hits := m.navigation(m.innerWidth(), m.counts())
		for _, hit := range hits {
			before, _, ok := strings.Cut(lines[y], tabs[hit.tab])
			x := l.Width(before) - 3
			if !ok || x < hit.start || x >= hit.end {
				t.Fatal("misaligned tab", width, hit)
			}
		}
	}
	for _, budget := range []int{12, 18, 24, 42} {
		chart := ansi.Strip(m.overviewActivity(budget))
		if l.Width(chart) > budget || strings.ContainsAny(chart, "█▇") || (budget >= 24 && !strings.HasPrefix(chart, "⣀⣀")) {
			t.Fatal(budget, chart)
		}
	}
}

func TestSnoozePaletteOnly(t *testing.T) {
	m := overviewFixture()
	if strings.Contains(ansi.Strip(m.View().Content), "Snooze") {
		t.Fatal("unexpected snooze hint or empty section")
	}
	press(m, ctrl('s'))
	if m.prompt != nil || m.notice != "" {
		t.Fatal("Ctrl-S opened snooze")
	}
	press(m, ctrl('k'))
	m.Update(tea.PasteMsg{Content: "snooze"})
	if len(m.overlay.options) != 1 || m.overlay.options[0].key != "snooze" {
		t.Fatal("missing palette action")
	}
	if strings.Contains(ansi.Strip(m.View().Content), "Ctrl-S") {
		t.Fatal("obsolete shortcut")
	}
}

func TestOverviewAttentionDotInsidePill(t *testing.T) {
	m := overviewFixture()
	m.plain = false
	m.Update(tea.WindowSizeMsg{Width: 153, Height: 32})
	counts := m.counts()
	counts[pending] = 1
	nav, hits := m.navigation(m.innerWidth(), counts)
	if !strings.Contains(ansi.Strip(nav), "Overview ●") || !strings.Contains(nav, paint("●", peach, accents[overview], true)) {
		t.Fatal("pending dot must precede the selected cap and share its background", nav)
	}
	m.changeView(workspace)
	nav, inactive := m.navigation(m.innerWidth(), counts)
	if !strings.Contains(ansi.Strip(nav), "Overview ● ") || hits[0] != inactive[0] {
		t.Fatal("switching tabs moved the pending marker", nav)
	}
	counts[pending] = 0
	nav, _ = m.navigation(m.innerWidth(), counts)
	if strings.Contains(nav, "●") {
		t.Fatal("stale attention marker", nav)
	}
}

func TestSlateHeaderSpacing(t *testing.T) {
	m := overviewFixture()
	m.orbitSymbols, m.softCaps, m.plain, m.orby = true, true, false, 1
	nav, _ := m.navigation(m.innerWidth(), m.counts())
	for _, part := range []string{m.symbol("◉") + " ORBIT", softLeft + " " + m.symbol(symbols[overview]) + " Overview", m.symbol(symbols[workspace]) + " Workspace", m.symbol("agents") + " Agents", softRight} {
		if !strings.Contains(ansi.Strip(nav), part) {
			t.Errorf("missing %q in %q", part, ansi.Strip(nav))
		}
	}
}
