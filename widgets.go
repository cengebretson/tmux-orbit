package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	activityView = iota
	heatmapView
	widgetCount
)

const rotationTicks = 10 * framesPerSecond

type headerWidgets struct {
	enabled, paused, hover bool
	view, ticks            int
}

func (m *model) switchWidget(delta int) {
	if !m.widgets.enabled || m.standalone {
		return
	}
	m.widgets.view = (m.widgets.view + delta + widgetCount) % widgetCount
	m.widgets.ticks = 0
	m.transition = nil
}

func (m *model) rotateWidgets() {
	w := &m.widgets
	if !w.enabled || w.paused || w.hover || m.static || m.blurred || m.standalone ||
		!m.framed() || m.help || m.overlay != nil || m.prompt != nil || m.busy {
		return
	}
	w.ticks++
	if w.ticks >= rotationTicks {
		m.switchWidget(1)
	}
}

// Interpolate terminal colors without changing the glyph or its cell width.
func widgetBlend(from, to string, amount float64) string {
	a, _ := strconv.ParseUint(from[1:], 16, 24)
	b, _ := strconv.ParseUint(to[1:], 16, 24)
	var result uint64
	for _, shift := range []int{16, 8, 0} {
		x, y := float64(a>>shift&255), float64(b>>shift&255)
		result |= uint64(math.Round(x+(y-x)*amount)) << shift
	}
	return fmt.Sprintf("#%06x", result)
}

// Fade only the graph before a rotation, keeping the total and controls legible.
func (m *model) widgetCell(code int, color string) string {
	if left := rotationTicks - m.widgets.ticks; left <= 2 && !m.widgets.hover && !m.blurred {
		color = widgetBlend(mantle, color, float64(left)/3)
	}
	return paint(string(rune(code)), color, mantle, false)
}

var heatColors = [...]string{"#41415a", "#6758a9", "#856eed", "#b27df5", "#e57ccf", "#fc838b", "#ffad68", "#ffda86"}

func (m *model) heatmap(levels [12]int) string {
	var bar strings.Builder
	for _, level := range levels {
		tone := heatColors[level]
		if level == 7 && !m.static && !m.blurred {
			tone = [...]string{"#ffcd78", "#ffda86", "#ffe5a4", "#fff0c4", "#ffe5a4", "#ffda86", "#ffcd78", "#ffc06a"}[m.frame%8]
		}
		bar.WriteString(m.widgetCell(0xf5868+level, tone))
	}
	return bar.String()
}
