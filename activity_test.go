package main

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestActivityCurveCells(t *testing.T) {
	m := overviewFixture()
	m.orbitSymbols, m.plain, m.static = true, false, false
	fallback := ansi.Strip(m.overviewActivity(40))
	if !strings.HasPrefix(fallback, "⣀") || !strings.HasSuffix(fallback, "3 / 12h ↻") {
		t.Fatal(fallback)
	}
	m.curve, m.softCaps = true, true
	w := l.Width(fallback)
	chart := ansi.Strip(m.overviewActivity(w))
	if l.Width(chart) != w || m.overviewActivity(w-1) != "" || !strings.HasSuffix(chart, "3 "+softLeft+"12h ↻"+softRight) {
		t.Fatal(chart)
	}
	for a := 0; a < 8; a++ {
		for b := 0; b < 8; b++ {
			var levels [12]int
			levels[10], levels[11] = a, b
			row := []rune(ansi.Strip(m.activityCurve(levels)))
			if len(row) != 12 || l.Width(string(row)) != 12 || row[10] != rune(0xF5800+8*a+b) || row[11] != rune(0xF5840+4*b) {
				t.Fatalf("incorrect segment %d to %d: %U", a, b, row)
			}
		}
	}
	m.frame = 5
	if chart == ansi.Strip(m.overviewActivity(w)) {
		t.Fatal("endpoint did not pulse")
	}
	m.static = true
	still := m.overviewActivity(w)
	m.frame = 0
	if still != m.overviewActivity(w) || m.cycleActivity() != nil || m.activityRange != 1 {
		t.Fatal("static graph should change range without animating")
	}
}

func TestActivityRangeAnimation(t *testing.T) {
	m := overviewFixture()
	m.curve, m.orbitSymbols, m.static, m.plain = true, true, false, false
	m.now = time.Unix(100000, 0)
	m.ps[0].events = []event{{at: 100000 - 11*3600}}
	m.Update(tea.KeyPressMsg{Code: tea.KeyF3})
	first := m.transition
	if first == nil || first.from[0] != 7 || m.activityRange != 1 {
		t.Fatal("missing 12h to 24h transition")
	}
	for range activityFrames / 2 {
		m.Update(activityStep{first})
	}
	bins := activityBins(m.ps, m.now.Unix(), 24)
	mid := m.activityLevels(bins, 1)
	if mid[0] == 7 || mid[0] == 0 || mid[6] == 0 {
		t.Fatal(mid)
	}
	m.cycleActivity()
	if m.transition.from != mid {
		t.Fatal("interrupted curve jumped")
	}
	m.Update(activityStep{first})
	if m.transition.frame != 0 {
		t.Fatal("stale animation advanced the new range")
	}
	for range activityFrames {
		m.Update(activityStep{m.transition})
	}
	if m.transition != nil || m.activityRange != 2 {
		t.Fatal("transition did not finish")
	}
}

func TestCurveMouseTargets(t *testing.T) {
	for _, width := range []int{120, 153} {
		m := overviewFixture()
		m.curve, m.orbitSymbols, m.softCaps, m.plain = true, true, true, false
		m.Update(tea.WindowSizeMsg{Width: width, Height: 30})
		row := strings.Split(ansi.Strip(m.View().Content), "\n")[m.tabsY()]
		prefix, _, ok := strings.Cut(row, softLeft+"12h ↻"+softRight)
		if !ok || l.Width(row) != width {
			t.Fatal(row)
		}
		click := func(x int) { m.Update(tea.MouseClickMsg{X: x, Y: m.tabsY(), Button: tea.MouseLeft}) }
		click(l.Width(prefix))
		click(l.Width(prefix) + 6)
		if m.activityRange != 2 || m.tab != overview {
			t.Fatal("selector caps missed")
		}
		click(l.Width(prefix) - 2)
		if m.tab != recent {
			t.Fatal("event count did not open History")
		}
	}
}
