package main

import (
	"math"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// Snapshots group panes by session, just like the workspace tree. Scale before
// filtering so searching and folding don't change the comparison.
func (m *model) updateSessionLines() {
	m.sessionLines = nil
	if !m.curve || m.plain || m.standalone {
		return
	}
	lines := make(map[string][12]int)
	peak := 1
	for ps := m.ps; len(ps) > 0; {
		key := ps[0].session
		n := 1
		for n < len(ps) && ps[n].session == key {
			n++
		}
		bins := activityBins(ps[:n], m.now.Unix(), activityHours[m.activityRange])
		for _, count := range bins {
			peak = max(peak, count)
		}
		lines[key] = bins
		ps = ps[n:]
	}
	for k, bins := range lines {
		lines[k] = scaledLevels(bins, peak)
	}
	m.sessionLines = lines
}

func (m *model) sessionLine(levels [12]int, bg string, glow float64) string {
	// Rotate mode requires Symbols 3.009. Curve-only clients may have 3.008.
	// Keep rows steady during header fades, pulses and view changes.
	if m.widgets.enabled {
		var bar strings.Builder
		for _, level := range levels {
			tone := widgetBlend(bg, heatColors[level], .79+.21*glow)
			bar.WriteString(paint(string(rune(0xf5868+level)), tone, bg, false))
		}
		return bar.String()
	}
	endpoint := sapphire
	if levels == ([12]int{}) {
		endpoint = edge
	}
	return drawCurve(levels, 0, endpoint, func(code int, tone string) string {
		return paint(string(rune(code)), widgetBlend(bg, tone, .62+.38*glow), bg, false)
	})
}

const glideDuration = 175 * time.Millisecond

type selectionGlide struct {
	start          time.Time
	from, position float64
	to             int
}
type glideStep struct {
	glide *selectionGlide
	at    time.Time
}

func (a *selectionGlide) next() tea.Cmd {
	return tea.Tick(16*time.Millisecond, func(t time.Time) tea.Msg { return glideStep{a, t} })
}
func (a *selectionGlide) at(t time.Time) float64 {
	u := min(1, max(0, float64(t.Sub(a.start))/float64(glideDuration)))
	return a.from + (float64(a.to)-a.from)*u*u*(3-2*u)
}

// Move focus immediately. Only the highlight lags, even on rapid key repeats.
func (m *model) navigate(i int) tea.Cmd {
	c := m.cur()
	old, top := c.index, c.top
	m.move(i)
	if old == c.index {
		return nil
	}
	if m.tab != workspace || m.static || m.plain || top != c.top {
		m.glide = nil
		return nil
	}
	from := float64(old)
	if m.glide != nil {
		from = m.glide.position
	}
	m.glide = &selectionGlide{start: time.Now(), from: from, position: from, to: c.index}
	return m.glide.next()
}
func (m *model) selectionStrength(key string, on bool) float64 {
	if a := m.glide; a != nil {
		for i := int(a.position); i <= int(a.position)+1 && i < len(m.list); i++ {
			if m.list[i].key == key {
				return 1 - math.Abs(a.position-float64(i))
			}
		}
		return 0
	}
	if on {
		return 1
	}
	return 0
}
