package main

import (
	"math"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

var activityTones = [...]string{lavender, "#acbbfc", "#a4bdfb", "#9cbffa", "#94c1f9", "#8cc3f8", "#84c5f7", "#7cc7f6", "#74c9f5", "#6ccbf4", "#64cdf3", sapphire}

// Only range changes need a faster clock than the normal five Hz pulse.
const activityFrames = 8

type activityTransition struct {
	from  [12]int
	frame int
}

type activityStep struct{ transition *activityTransition }

func (a *activityTransition) next() tea.Cmd {
	return tea.Tick(40*time.Millisecond, func(time.Time) tea.Msg { return activityStep{a} })
}

func (m *model) cycleActivity() tea.Cmd {
	m.widgets.ticks = 0
	old := activityHours[m.activityRange]
	m.activityRange = (m.activityRange + 1) % len(activityHours)
	m.updateSessionLines()
	if !m.curve || m.static || m.standalone || !m.framed() {
		m.transition = nil
		return nil
	}
	bins := activityBins(m.ps, m.now.Unix(), old)
	peak := 1
	for _, n := range bins {
		peak = max(peak, n)
	}
	// A second click starts from the visible shape, even mid-transition.
	m.transition = &activityTransition{from: m.activityLevels(bins, peak)}
	return m.transition.next()
}

func scaledLevels(bins [12]int, peak int) [12]int {
	for i, n := range bins {
		bins[i] = (7*n + peak/2) / peak
	}
	return bins
}
func (m *model) activityLevels(bins [12]int, peak int) [12]int {
	bins = scaledLevels(bins, peak)
	if a := m.transition; a != nil {
		t := float64(a.frame) / activityFrames
		t = t * t * (3 - 2*t)
		for i, start := range a.from {
			bins[i] = start + int(math.Round(t*float64(bins[i]-start)))
		}
	}
	return bins
}

func drawCurve(levels [12]int, phase int, endpoint string, cell func(int, string) string) string {
	// The font packs 8x8 joins followed by 8 heights of 4 endpoint sizes.
	var chart strings.Builder
	for i, start := range levels[:11] {
		end := levels[i+1]
		tone := activityTones[i]
		if start == 0 && end == 0 {
			tone = edge
		}
		chart.WriteString(cell(0xf5800+start*8+end, tone))
	}
	chart.WriteString(cell(0xf5840+levels[11]*4+phase, endpoint))
	return chart.String()
}
func (m *model) activityCurve(levels [12]int) string {
	phase := 1
	if !m.static && !m.blurred {
		phase = [...]int{0, 0, 1, 2, 3, 3, 3, 2, 1, 0}[m.frame%10]
	}
	tone := [...]string{sapphire, "#84daf8", "#97e8fc", "#a7f3ff"}[phase]
	return drawCurve(levels, phase, tone, m.widgetCell)
}
