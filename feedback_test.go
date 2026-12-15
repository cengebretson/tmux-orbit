package main

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestOrbitQualifiers(t *testing.T) {
	for query, id := range map[string]string{"@codex tests": "%2", "#working": "%2", "#blocked": "%1", "DEMO-1": "%2", "@claude": "%3"} {
		m := overviewFixture()
		m.ps[0].state = "blocked"
		m.ps[3].claimed = true
		m.Update(tea.PasteMsg{Content: query})
		if len(m.list) != 1 || m.selected().id != id {
			t.Errorf("%s got %s (%d rows)", query, m.selected().id, len(m.list))
		}
	}
	m := overviewFixture()
	m.Update(tea.PasteMsg{Content: "/work"})
	if len(m.list) == 0 {
		t.Fatal("no session")
	}
	for _, r := range m.list {
		if r.sname != "work" {
			t.Fatal("wrong linked session")
		}
	}
}

func TestProjectSearchIncludesShell(t *testing.T) {
	m := overviewFixture()
	m.ps[3].project = "DEMO-25"
	m.Update(tea.PasteMsg{Content: "demo-25"})
	if len(m.list) != 1 || m.selected().id != "%3" {
		t.Fatal("missing shell pane")
	}
}

func TestActionPrefixAndChart(t *testing.T) {
	m := overviewFixture()
	key := m.selected().key
	m.Update(tea.PasteMsg{Content: ">rename"})
	if m.overlay == nil || m.overlay.filter.Value() != "rename" || len(m.overlay.options) == 0 || m.busy {
		t.Fatal("expected filtered palette")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.selected().key != key || m.cur().input.Value() != "" {
		t.Fatal("selection lost")
	}
	line := strings.Split(ansi.Strip(m.View().Content), "\n")[m.tabsY()]
	left, _, ok := strings.Cut(line, "/ 12h")
	if !ok {
		t.Fatal(line)
	}
	m.Update(tea.MouseClickMsg{X: l.Width(left), Y: m.tabsY(), Button: tea.MouseLeft})
	if m.tab != recent {
		t.Fatal("chart did not open History")
	}
}

func TestFeedbackLifetime(t *testing.T) {
	m := overviewFixture()
	m.static = false
	ps := append([]pane(nil), m.ps...)
	ps[0].mark.id = "new"
	m.Update(snapshot{panes: ps})
	r := row{pane: ps[0], kind: leaf}
	if !m.fresh(m.feedback.requestAt) || m.rowBackground(r) == mantle {
		t.Fatal("missing request feedback")
	}
	width := l.Width(m.wordmark(1, 1))
	next := append([]pane(nil), ps...)
	next[0].state = "done"
	m.Update(snapshot{panes: next})
	logo := m.wordmark(1, 0)
	if !strings.Contains(ansi.Strip(logo), "✓") || l.Width(logo) != width {
		t.Fatal("completion shifted header")
	}
	m.static = true
	if strings.Contains(ansi.Strip(m.wordmark(1, 0)), "✓") || m.rowBackground(r) != mantle {
		t.Fatal("static mode animated")
	}
	m.static = false
	m.now = m.now.Add(3 * time.Second)
	m.Update(snapshot{panes: next})
	if m.fresh(m.feedback.completedAt) || m.rowBackground(r) != mantle {
		t.Fatal("snapshot replayed feedback")
	}
}

func TestActivityRange(t *testing.T) {
	m := overviewFixture()
	key := m.selected().key
	line := strings.Split(ansi.Strip(m.View().Content), "\n")[m.tabsY()]
	left, _, ok := strings.Cut(line, "12h ↻")
	if !ok {
		t.Fatal(line)
	}
	m.Update(tea.MouseClickMsg{X: l.Width(left) + 1, Y: m.tabsY(), Button: tea.MouseLeft})
	for _, want := range []int64{24, 1, 3, 6, 12} {
		if activityHours[m.activityRange] != want || m.tab != overview || m.selected().key != key {
			t.Fatal("wrong range or selection", want)
		}
		now := int64(100000)
		span := want * 3600
		p := pane{id: "%1", events: []event{{at: now, repeats: []int64{now - span/12, now - span + 1, now - span, now + 1}}}}
		bins := activityBins([]pane{p, p}, now, want)
		if bins != [12]int{0: 1, 10: 1, 11: 1} {
			t.Fatal(want, bins)
		}
		m.Update(tea.KeyPressMsg{Code: tea.KeyF3})
	}
}

func TestRenameUsesReadableTarget(t *testing.T) {
	m := overviewFixture()
	r := m.selected()
	m.openAction("ctrl+r")
	if m.overlay == nil || !m.overlay.target.sameTarget(r) {
		t.Fatal("wrong rename target")
	}
	v := ansi.Strip(m.View().Content)
	if !strings.Contains(v, "Rename pane") || !strings.Contains(v, r.displayName()) || strings.Contains(v, r.destination()) {
		t.Fatal("unexpected rename path")
	}
}
