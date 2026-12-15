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

// Keep the same cell width for powerline caps and the plain fallback.
func (m *model) pill(s, fg, bg, outer string) string {
	if m.plain {
		return paint(" "+s+" ", fg, bg, true)
	}
	return paint("", bg, outer, false) + paint(s, fg, bg, true) + paint("", bg, outer, false)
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

func (m *model) masthead(w, working, waiting, idle int) string {
	orbit := "◉"
	if working > 0 && !m.static {
		orbit = string([]rune("◐◓◑◒")[m.frame/2%4])
	}
	logo := paint(orbit+" ", lavender, mantle, true)
	for i, c := range "ORBIT" {
		logo += paint(string(c), []string{mauve, "#bfaffc", lavender, blue, sapphire}[i], mantle, true)
	}
	stats := paint(fmt.Sprintf("● %d working", working), sapphire, mantle, false) +
		paint(fmt.Sprintf("   ◆ %d waiting", waiting), peach, mantle, false) +
		paint(fmt.Sprintf("   ○ %d idle", idle), muted, mantle, false)
	space := w - l.Width(logo) - l.Width(stats)
	if space < 14 {
		return pair(logo, stats, w, mantle)
	}
	trail := paint("  · ✦  ", mauve, mantle, false) + paint(strings.Repeat("─", space-12), surface, mantle, false) + paint("  ·  ", edge, mantle, false)
	return logo + trail + stats
}

func (m *model) emptyState(msg string, w, h int) []string {
	if !m.framed() {
		return []string{fill(paint("  "+msg, muted, base, false), w, base)}
	}
	var lines []string
	center := func(s, fg string, bold bool) {
		s = ansi.Truncate(s, w, "…")
		lines = append(lines, fill(paint(strings.Repeat(" ", (w-l.Width(s))/2)+s, fg, base, bold), w, base))
	}
	for i := 0; i < (h-7)/2; i++ {
		center("", text, false)
	}
	center("✦           ·", lavender, false)
	center("╭─────────╮", edge, false)
	center("·    │    ◉    │    ✧", mauve, true)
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
		lines = append(lines, paint("  ▎ ", accent, base, true)+fill(paint(" "+line, accent, tint(accent), true), w-6, tint(accent))+paint("  ", text, base, false))
	}
	return lines
}

// Wrap already styled text without changing its inner cell widths.
func (m *model) roundedRow(inner, bg, outer string) string {
	if m.plain {
		return paint(" ", text, bg, false) + inner + paint(" ", text, bg, false)
	}
	return paint("", bg, outer, false) + inner + paint("", bg, outer, false)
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
