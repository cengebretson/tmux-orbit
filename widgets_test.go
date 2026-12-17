package main

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func widgetFixture() *model {
	m := overviewFixture()
	m.curve, m.orbitSymbols, m.widgets.enabled = true, true, true
	m.static, m.plain = false, false
	return m
}

func TestWidgetRotation(t *testing.T) {
	m := widgetFixture()
	before := m.selected().key
	tick := func(n int) {
		for range n {
			m.Update(pulse(m.now.Add(time.Second / framesPerSecond)))
		}
	}
	tick(rotationTicks - 1)
	if m.widgets.view != activityView {
		t.Fatal("rotated early")
	}
	tick(1)
	if m.widgets.view != heatmapView {
		t.Fatal("expected heatmap")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyF7})
	tick(rotationTicks)
	if m.widgets.view != heatmapView {
		t.Fatal("pause ignored")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyF6})
	if m.widgets.view != activityView {
		t.Fatal("manual switch while paused")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyF7})
	tick(rotationTicks)
	if m.widgets.view != heatmapView || m.selected().key != before {
		t.Fatal("rotation disturbed selection")
	}
	m.static = true
	tick(rotationTicks)
	if m.widgets.view != heatmapView {
		t.Fatal("static mode rotated")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyF3})
	if m.widgets.view != heatmapView || m.activityRange != 1 || m.transition != nil {
		t.Fatal("F3 must expose and change the heatmap range immediately")
	}
}

func TestWidgetHoverWheelAndClick(t *testing.T) {
	for _, width := range []int{120, 153} {
		m := widgetFixture()
		m.Update(tea.WindowSizeMsg{Width: width, Height: 30})
		line := strings.Split(ansi.Strip(m.View().Content), "\n")[m.tabsY()]
		left, _, ok := strings.Cut(line, ansi.Strip(m.overviewActivity(24)))
		if !ok || l.Width(line) != width {
			t.Fatal(line)
		}
		x, y := l.Width(left)+3, m.tabsY()
		m.Update(tea.MouseMotionMsg{X: x, Y: y})
		for range rotationTicks {
			m.rotateWidgets()
		}
		if !m.widgets.hover || m.widgets.view != activityView {
			t.Fatal("hover did not hold")
		}
		m.Update(tea.MouseWheelMsg{X: x, Y: y, Button: tea.MouseWheelUp})
		if m.widgets.view != heatmapView {
			t.Fatal("wheel wrap")
		}
		m.Update(tea.MouseClickMsg{X: x + 18, Y: y, Button: tea.MouseLeft})
		if m.activityRange != 1 || m.tab != overview {
			t.Fatal("heatmap range")
		}
		m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
		if m.tab != recent {
			t.Fatal("heatmap missed History")
		}
		m.Update(tea.MouseWheelMsg{X: x, Y: y, Button: tea.MouseWheelUp})
		m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
		if m.widgets.view != activityView || m.tab != recent {
			t.Fatal("wheel did not return to Activity and open History")
		}
		m.Update(tea.MouseMotionMsg{X: 1, Y: y + 3})
		if m.widgets.hover {
			t.Fatal("hover stuck")
		}
	}
}
