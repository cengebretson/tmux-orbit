package main

import (
	"fmt"
	"strings"

	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	lavender = "#b4befe"
	sapphire = "#74c7ec"
)

const softLeft, softRight = "\ue0b9", "\ue0bb"

func (m *model) caps(bg, outer string) (string, string) {
	// The dialog flattens background colors. Without the matching fill,
	// cap glyphs would turn into bright brackets. Keep their cells instead.
	if m.dimBackdrop {
		return " ", " "
	}
	left, right := "", ""
	if m.softCaps {
		left, right = softLeft, softRight
	}
	return paint(left, bg, outer, false), paint(right, bg, outer, false)
}

// Keep the same cell width for powerline caps and the plain fallback.
func (m *model) pill(s, fg, bg, outer string) string {
	if m.plain {
		return paint(" "+s+" ", fg, bg, true)
	}
	return m.roundedRow(paint(s, fg, bg, true), bg, outer)
}

// Keep disclosure markers one cell wide in both icon and plain modes.
func disclosure(collapsed bool) string {
	if collapsed {
		return "▶"
	}
	return "▼"
}

func tint(accent string) string {
	switch accent {
	case green:
		return "#26363a"
	case peach:
		return "#382e35"
	case red:
		return "#392939"
	case blue:
		return "#263453"
	case mauve:
		return "#332d48"
	}
	return surface
}

func (m *model) stats() (working, idle int) {
	for _, r := range agents(m.ps) {
		switch r.status() {
		case "Working":
			working++
		case "Idle":
			idle++
		}
	}
	return
}

const (
	workingHit = iota
	waitingHit
	doneHit
	idleHit
)

func (m *model) counters(w, working, waiting, idle int) (string, []tabHit) {
	if m.standalone {
		return "", nil
	}
	done := 0
	for _, r := range inboxRows(m.queuePanes(pending), pending) {
		if r.state == "done" && !completionExpired(m.now.Unix(), completionTime(r.pane), r.completionReason()) {
			done++
		}
	}
	var stats string
	var hits []tabHit
	for i, c := range []struct {
		n                 int
		icon, name, color string
	}{
		{working, m.workingGlyph(), "working", blue}, {waiting, "◆", "waiting", peach}, {done, "✓", "done", green}, {idle, "○", "idle", muted},
	} {
		if c.n == 0 {
			continue
		}
		if stats != "" {
			stats += paint("   ", text, mantle, false)
		}
		start := l.Width(stats)
		pulse := i == 1 && m.fresh(m.feedback.requestAt) && m.frame%4 < 2
		if pulse {
			c.color = "#ffe3c9"
		}
		stats += paint(fmt.Sprintf("%s %d %s", m.symbol(c.icon), c.n, c.name), c.color, mantle, pulse)
		hits = append(hits, tabHit{i, start, l.Width(stats)})
	}
	for i := range hits {
		hits[i].start += w - l.Width(stats)
		hits[i].end += w - l.Width(stats)
	}
	return stats, hits
}

func (m *model) wordmark(working, waiting int) string {
	tone := lavender
	if waiting > 0 {
		tone = peach
	} else if working > 0 {
		tone = sapphire
	}
	orbit := " ◉ "
	if working > 0 && !m.static {
		orbit = [...]string{"⠂◉ ", "⠈◉ ", " ◉⠁", " ◉⠐", " ◉⠠", " ◉⡀", "⢀◉ ", "⠄◉ "}[m.frame/2%8]
	}
	if m.orbitSymbols {
		orbit = " " + m.symbol("◉") + " "
	}
	if m.fresh(m.feedback.completedAt) {
		orbit = " " + m.symbol("✓") + " "
		tone = [...]string{green, "#87c494", "#668e7c", "#455269"}[max(0, m.now.Sub(m.feedback.completedAt).Milliseconds()/500)]
	}
	logo := paint(orbit, tone, mantle, true)
	for i, c := range "ORBIT" {
		logo += paint(string(c), []string{mauve, "#bfaffc", lavender, blue, sapphire}[i], mantle, true)
	}
	return logo
}

func (m *model) emptyState(msg string, w, h int) []string {
	if !m.framed() {
		return []string{fill(paint("  "+msg, muted, mantle, false), w, mantle)}
	}
	var lines []string
	center := func(s, fg string, bold bool) {
		s = ansi.Truncate(s, w, "…")
		lines = append(lines, fill(paint(strings.Repeat(" ", (w-l.Width(s))/2)+s, fg, mantle, bold), w, mantle))
	}
	for i := 0; i < (h-7)/2; i++ {
		center("", text, false)
	}
	center("✦           ·", lavender, false)
	center("╭─────────╮", edge, false)
	center("·    │    "+m.symbol("◉")+"    │    ✧", mauve, true)
	center("╰─────────╯", edge, false)
	center("", text, false)
	title, note, _ := strings.Cut(msg, " · ")
	center(title, text, true)
	center(note, muted, false)
	return lines
}

func questionLines(s string, w int, accent string) []string {
	var lines []string
	for _, line := range strings.Split(ansi.Hardwrap(s, w-7, true), "\n") {
		lines = append(lines, paint("  ▎ ", accent, mantle, true)+fill(paint(" "+line, accent, tint(accent), true), w-6, tint(accent))+paint("  ", text, mantle, false))
	}
	return lines
}

// Wrap already styled text without changing its inner cell widths.
func (m *model) foldedHeading(name string, count int, accent, detail string, w int) string {
	prefix, suffix := " "+m.disclosure(true)+" ", fmt.Sprintf("  %d", count)
	label := prefix + ansi.Truncate(name, max(0, w-2-l.Width(prefix+suffix)), "…") + suffix
	hint := "   ·   Enter to expand"
	if m.treeView() && m.trees.marks != nil {
		hint = "   ·   Right to expand"
	}
	if l.Width(label+hint) <= w-2 {
		label += hint
	}
	if l.Width(label)+l.Width(detail)+2 > w-2 {
		detail = ""
	}
	line := pair(paint(label, accent, surface, true), paint(detail, muted, surface, false), w-2, surface)
	return m.roundedRow(line, surface, mantle)
}

func (m *model) roundedRow(inner, bg, outer string) string {
	if m.plain {
		return paint(" ", text, bg, false) + inner + paint(" ", text, bg, false)
	}
	left, right := m.caps(bg, outer)
	return left + inner + right
}

func panelTone(accent string) string {
	switch accent {
	case green:
		return "#739b80"
	case peach:
		return "#b78570"
	case red:
		return "#ae6682"
	case blue:
		return "#668cc0"
	case mauve:
		return "#977dbb"
	default:
		return "#737b97"
	}
}
