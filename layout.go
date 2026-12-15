package main

import (
	"fmt"
	"os"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
)

var accents = [tabCount]string{"#b4befe", peach, blue, mauve, green}
var symbols = [tabCount]string{"󰆍", "󱐋", "󰚩", "󰒲", "󰋚"}

type pulse time.Time

func tick() tea.Cmd {
	return tea.Tick(250*time.Millisecond, func(t time.Time) tea.Msg { return pulse(t) })
}

func (m *model) framed() bool { return m.w >= 80 && m.h >= 22 }

func (m *model) innerWidth() int {
	if m.framed() {
		return m.w - 6
	}
	return m.w
}

func (m *model) bodyHeight() int {
	if m.framed() {
		return m.h - 10
	}
	return max(1, m.h-5)
}

func (m *model) gap() int {
	if m.framed() && m.preview && m.w >= 100 && m.saved == nil {
		return 3
	}
	return 0
}

func (m *model) panelWidth() int {
	w := m.innerWidth()
	if m.w < 100 || m.saved != nil {
		return w - 2
	}
	return (w-m.gap())*44/100 - 2
}

// Inbox requests precede compact working rows. Both sections share one cursor.
type listLayout struct{ cards, height, limit int }

func (m *model) listLayout() listLayout {
	return listLayout{m.cardCount(), m.rowHeight(), m.bodyHeight()}
}

func (l listLayout) span(i int) int {
	if i >= l.cards {
		return 1
	}
	return l.height
}

// Reserve one line for the working heading whenever workers are visible.
func (l listLayout) first(end int) int {
	space := l.limit
	if end >= l.cards {
		space--
	}
	for i := end; i >= 0; i-- {
		space -= l.span(i)
		if space < 0 {
			return i + 1
		}
	}
	return 0
}

type listSlot struct {
	index, y, height int
	heading          bool
}

func (m *model) slots() []listSlot {
	l := m.listLayout()
	var slots []listSlot
	top := m.cur().top
	y := 0
	for i := top; i < len(m.list); i++ {
		heading := i == max(top, l.cards)
		if heading {
			y++
		}
		h := l.span(i)
		if y+h > l.limit {
			break
		}
		slots = append(slots, listSlot{i, y, h, heading})
		y += h
	}
	return slots
}

func (m *model) rowHeight() int {
	if m.compact || m.tab == workspace || m.w < 80 || m.h < 14 {
		return 1
	}
	h := m.bodyHeight()
	if m.framed() && h >= 6*max(1, m.cardCount()) {
		return 6
	}
	if h >= 5*max(1, m.cardCount()) {
		return 5
	}
	return 4
}

func (m *model) icon(glyph string) string {
	if m.plain {
		return ""
	}
	return glyph + "  "
}

func (m *model) identity(p pane) string {
	switch p.agent {
	case "Codex":
		return m.icon("󰚩") + p.agent
	case "Claude":
		return "✳  " + p.agent
	}
	return m.icon("󰆍") + p.agent
}

func (m *model) pulsing(p pane) bool {
	age := m.now.Unix() - p.mark.updated
	return !m.static && p.mark.updated > 0 && age >= 0 && age < 12 && m.frame%8 >= 4
}

func (m *model) badge(p pane) (string, string, string) {
	glyph, at := "●", p.mark.updated
	switch p.status() {
	case "Working":
		at = p.started
		if !m.static {
			glyph = string([]rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")[m.frame%10])
		}
	case "Idle":
		glyph = "○"
		at = 0
	case "Input required":
		glyph = "◆"
		if m.pulsing(p) {
			glyph = "◇"
		}
	case "Done":
		glyph = "✓"
	case "Blocked":
		glyph = "▲"
	case "Snoozed":
		return "◷ Snoozed", "Until " + wakeTime(p.mark.until), mauve
	}
	if !m.plain {
		switch p.status() {
		case "Review":
			glyph = "󰈈"
		case "Blocked":
			glyph = "󰀪"
		case "Done":
			glyph = "󰄬"
		}
	}
	return glyph + " " + p.status(), m.elapsed(at), hue(p)
}

func projectName(s string) string {
	key, slug, ok := strings.Cut(s, " · ")
	if !ok || !strings.Contains(key, "-") || !strings.Contains(slug, "-") || strings.ContainsAny(slug, " /") {
		return s
	}
	rs := []rune(strings.ReplaceAll(slug, "-", " "))
	rs[0] = unicode.ToUpper(rs[0])
	return key + " · " + string(rs)
}

func shortPath(s string) string {
	home, err := os.UserHomeDir()
	if err == nil && home != "" && (s == home || strings.HasPrefix(s, home+"/")) {
		return "~" + s[len(home):]
	}
	return s
}

func (m *model) banner(w int, counts [tabCount]int, working, idle int) []string {
	logo := paint("◉ ORBIT", mauve, mantle, true)
	nav, _ := m.navigation(w, counts)
	q, fg := m.cur().query, text
	if q == "" {
		q = "Search sessions, projects, tasks…"
		fg = muted
	}
	searchWidth := w
	if m.framed() {
		searchWidth -= 2
	}
	result := fmt.Sprintf(" %d  ", len(m.list))
	if m.tab == pending && searchWidth >= 54 {
		n := m.cardCount()
		result = fmt.Sprintf(" %d waiting · %d working  ", n, len(m.list)-n)
	}
	search := pair(paint("  "+first(m.icon(""), "› "), blue, surface, true)+paint(q, fg, surface, false)+paint(m.suggestion(), muted, surface, false), paint(result, muted, surface, false), searchWidth-2, surface)
	search = m.roundedRow(search, surface, mantle)
	if !m.framed() {

		return []string{fill(logo+paint("  ", text, mantle, false)+nav, w, mantle), search, paint(strings.Repeat("─", w), edge, mantle, false)}
	}
	line := func(a, b string) string { return paint(a+strings.Repeat("─", w-2)+b, edge, mantle, false) }
	search = paint("│", edge, mantle, false) + search + paint("│", edge, mantle, false)
	total := fmt.Sprintf("%d agents", counts[active])
	if counts[active] == 1 {
		total = "1 agent"
	}
	meta := paint(total, muted, mantle, false)
	return []string{m.masthead(w, working, counts[pending], idle), pair(nav, meta, w, mantle), line("╭", "╮"), search, line("╰", "╯"), fill("", w, mantle)}
}

func (m *model) finish(lines []string, hints string) string {
	w := m.innerWidth()
	footer := ""
	for _, item := range strings.Split(strings.TrimSpace(hints), "  ") {
		key, name, ok := strings.Cut(strings.TrimSpace(item), " ")
		if !ok || m.notice != "" || m.busy || m.err != nil || m.prompt != nil || m.help {
			footer = paint(hints, green, mantle, false)
			break
		}
		part := m.pill(key, blue, surface, mantle) + paint(" "+name+"  ", text, mantle, false)
		if l.Width(footer+part) > w {
			break
		}
		footer += part
	}
	lines = append(lines, paint(strings.Repeat("─", w), edge, mantle, false), fill(footer, w, mantle))
	if m.framed() {
		left, right := paint("│  ", edge, mantle, false), paint("  │", edge, mantle, false)
		for i := range lines {
			lines[i] = left + lines[i] + right
		}
		rule := strings.Repeat("─", m.w-2)
		lines = append([]string{paint("╭"+rule+"╮", edge, mantle, false)}, lines...)
		lines = append(lines, paint("╰"+rule+"╯", edge, mantle, false))
	}
	return strings.Join(lines, "\n")
}

func (m *model) navigation(w int, counts [tabCount]int) (string, []tabHit) {
	var pills []string
	for i, name := range tabs {
		if i != workspace {
			name += fmt.Sprintf(" %d", counts[i])
		}
		bg, fg := surface, text
		if m.hoverTab == i+1 {
			bg, fg = "#41455e", lavender
		}
		if m.tab == i {
			bg, fg = accents[i], crust
		}
		left, right := "", ""
		if !m.plain && m.framed() {
			left = paint("", bg, mantle, false)
			right = paint("", bg, mantle, false)
		}
		if w >= 94 {
			name = m.icon(symbols[i]) + name
		}
		pills = append(pills, left+paint(" "+name+" ", fg, bg, i == m.tab)+right)
	}
	nav := strings.Join(pills, paint("  ", text, mantle, false))

	x := 0
	if !m.framed() {
		x = l.Width("◉ ORBIT  ")
	}
	if l.Width(nav)+x > w {
		return pills[m.tab] + paint("   Tab ›", muted, mantle, false), nil
	}
	var hits []tabHit
	for i, p := range pills {
		end := x + l.Width(p)
		hits = append(hits, tabHit{i, x, end})
		x = end + 2
	}
	return nav, hits
}
