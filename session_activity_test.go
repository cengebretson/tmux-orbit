package main

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestSessionActivity(t *testing.T) {
	m := newModel(false)
	m.now = time.Unix(100000, 0)
	m.curve, m.plain, m.static = true, false, true
	ps := fixture()
	ps[0].events = []event{{at: 99990, repeats: []int64{99980, 99970}}}
	ps[1].events = []event{{at: 99960}, {at: 40000}}
	ps[2].events = ps[1].events
	m.Update(snapshot{panes: []pane{ps[0], ps[1], ps[1], ps[2]}})
	if m.sessionLines["$1"][11] != 7 || m.sessionLines["$2"][11] != 2 {
		t.Fatal(m.sessionLines)
	}
	m.cycleActivity()
	if m.sessionLines["$2"][3] != 2 {
		t.Fatal(m.sessionLines)
	}
	r := m.list[0]
	for _, w := range []int{24, 70} {
		line := ansi.Strip(m.tree(r, w, true, m.columns(w)))
		cells := strings.IndexFunc(line, func(c rune) bool { return c >= 0xf5800 && c <= 0xf585f })
		if (cells >= 0) != (w == 70) || l.Width(line) != w || !strings.Contains(line, "tools") {
			t.Fatal(line)
		}
	}
	m.widgets.enabled = true
	m.static = false
	row := func(w int) string { return m.tree(r, w, true, m.columns(w)) }
	first := row(70)
	var want strings.Builder
	for _, level := range m.sessionLines[r.session] {
		want.WriteRune(rune(0xf5868 + level))
	}
	if !strings.Contains(ansi.Strip(first), want.String()) || l.Width(first) != 70 || strings.Contains(ansi.Strip(row(24)), want.String()) {
		t.Fatal("session heatmap layout", first)
	}
	m.frame, m.widgets.ticks = 3, rotationTicks-1
	if row(70) != first {
		t.Fatal("session heatmap changed during header animation")
	}
	m.Update(snapshot{panes: ps, standalone: true})
	if m.sessionLines != nil {
		t.Fatal("standalone activity")
	}
}

func TestWorkspaceGlide(t *testing.T) {
	m := newModel(false)
	m.static, m.plain = false, false
	m.Update(tea.WindowSizeMsg{Width: 150, Height: 30})
	m.Update(snapshot{panes: fixture()})
	m.move(0)
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	a := m.glide
	if a == nil || m.selected().key != m.list[1].key {
		t.Fatal("focus should move immediately")
	}
	m.Update(glideStep{a, a.start.Add(glideDuration / 2)})
	if m.selectionStrength(m.list[0].key, false) != .5 || m.selectionStrength(m.list[1].key, true) != .5 {
		t.Fatal("midpoint")
	}
	m.navigate(2)
	b := m.glide
	m.Update(glideStep{a, a.start.Add(glideDuration)})
	if b == nil || b.from != .5 || m.glide != b {
		t.Fatal("interrupted glide")
	}
	m.Update(glideStep{b, b.start.Add(glideDuration)})
	if m.glide != nil || m.selected().key != m.list[2].key {
		t.Fatal("final focus")
	}
	m.static = true
	if m.navigate(1) != nil || m.glide != nil {
		t.Fatal("motion in static mode")
	}
}
