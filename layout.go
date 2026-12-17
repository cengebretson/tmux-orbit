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

var accents = [tabCount]string{"#b4befe", peach, blue, mauve, green, sapphire}
var symbols = [tabCount]string{"󰆍", "󱐋", "󰚩", "󰒲", "󰋚", "󰕮"}

type pulse time.Time

const framesPerSecond = 5

func tick() tea.Cmd {
	return tea.Tick(time.Second/framesPerSecond, func(t time.Time) tea.Msg { return pulse(t) })
}

func (m *model) framed() bool { return m.w >= 80 && m.h >= 22 }

func (m *model) innerWidth() int {
	if m.framed() {
		return m.w - 6
	}
	return m.w
}

func (m *model) tabsY() int {
	if !m.framed() {
		return 0
	}
	if m.innerWidth() >= 140 {
		return 1
	}
	return 2
}

func (m *model) bodyY() int {
	if !m.framed() || m.h >= 26 {
		return m.searchY() + 2
	}
	return m.searchY() + 1
}

func (m *model) footerGap() int {
	if m.framed() && m.h >= 32 {
		return 1
	}
	return 0
}

func (m *model) bodyHeight() int {
	if m.framed() {
		return m.h - m.bodyY() - 3 - m.footerGap()
	}
	return max(1, m.h-m.bodyY()-2)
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
type listLayout struct {
	cards, height, limit int
	grouped              []row
}

func (m *model) listLayout() listLayout {
	l := listLayout{cards: m.cardCount(), height: m.rowHeight(), limit: m.bodyHeight()}
	if m.tab == overview {
		l.grouped = m.list
	}
	return l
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
		if len(l.grouped) > 0 && !l.grouped[i].folded && (i == end || l.grouped[i].section != l.grouped[i+1].section) {
			space--
		}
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
		if len(l.grouped) > 0 {
			heading = !l.grouped[i].folded && (i == top || l.grouped[i].section != l.grouped[i-1].section)
		}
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
	if m.tab == recent || m.tab == overview || m.compact || m.tab == workspace || m.w < 80 || m.h < 14 {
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
	return m.symbol(glyph) + "  "
}

func (m *model) identity(p pane) string {
	switch p.agent {
	case "Codex":
		return m.icon("󰚩") + p.agent
	case "Claude":
		return m.symbol("✳") + "  " + p.agent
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
		glyph = m.workingGlyph()
	case "Idle":
		glyph = m.icons.idle
		if m.plain {
			glyph = "○"
		}
		at = 0
	case "Input required":
		glyph = m.icons.input
		if m.plain {
			glyph = "?"
		}
	case "Done":
		glyph = m.icons.done
		if m.plain {
			glyph = "✓"
		}
	case "Blocked":
		glyph = m.icons.blocked
		if m.plain {
			glyph = "▲"
		}
	case "Review":
		glyph = m.icons.review
		if m.plain {
			glyph = "◉"
		}
	case "Snoozed":
		glyph = m.icons.snoozed
		if m.plain {
			glyph = "◷"
		}
		return m.symbol(glyph) + " Snoozed", "Until " + wakeTime(p.mark.until), mauve
	}
	stamp := m.elapsed(at)
	if p.status() == "Working" && at > 0 && m.leftWidth() >= 64 && !m.plain {
		mins := (m.now.Unix() - at) / 60
		switch {
		case mins >= 60:
			stamp = "▂▄▆ " + stamp
		case mins >= 30:
			stamp = "▂▄  " + stamp
		case mins >= 10:
			stamp = "▂   " + stamp
		}
	}
	tone := hue(p)
	if p.state == "input" && m.pulsing(p) {
		tone = "#ffe3c9"
	}
	return m.symbol(glyph) + " " + p.status(), stamp, tone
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

func (m *model) activityPosition(w, navWidth, statsWidth int) (string, int) {
	if m.standalone {
		return "", w
	}
	end := w
	if m.tabsY() == 1 && statsWidth > 0 {
		end -= statsWidth + 5
	}
	chart := m.overviewActivity(end - navWidth - 3)
	return chart, end - l.Width(chart)
}

func (m *model) banner(w int, counts [tabCount]int, working, idle int) []string {
	logo := paint(m.symbol("◉")+" ORBIT", mauve, mantle, true)
	nav, _ := m.navigation(w, counts)
	search := m.searchBar(w)
	if !m.framed() {
		bottom := paint(strings.Repeat("─", w), edge, mantle, false)
		return []string{fill(logo+paint("  ", text, mantle, false)+nav, w, mantle), search, bottom}
	}
	blank := fill("", w, mantle)
	stats, _ := m.counters(w, working, counts[pending], idle)
	var lines []string
	if m.tabsY() != 1 {
		lines = append(lines, pair(m.wordmark(working, counts[pending]), stats, w, mantle))
		stats = ""
	}
	chart, x := m.activityPosition(w, l.Width(nav), l.Width(stats))
	if chart != "" {
		nav = fill(nav, x, mantle) + chart
		if stats != "" {
			nav += paint("  │  ", edge, mantle, false)
		}
	}
	nav = pair(nav, stats, w, mantle)
	lines = append(lines, fill(nav, w, mantle), blank, search)
	if m.bodyY() > m.searchY()+1 {
		lines = append(lines, blank)
	}
	return lines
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
		part := m.pill(m.symbol(key), blue, surface, mantle) + paint(" "+name+"  ", text, mantle, false)
		if l.Width(footer+part) > w {
			break
		}
		footer += part
	}
	if m.footerGap() > 0 {
		lines = append(lines, fill("", w, mantle))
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
	if m.standalone {
		title := paint("Workspace", lavender, mantle, true)
		if m.tabsY() == 1 {
			title = m.wordmark(0, 0) + paint("  │  ", edge, mantle, false) + title
		}
		hint := "Install tmux-attention for agent views"
		if m.framed() && l.Width(title)+len(hint)+4 <= w {
			title = pair(title, paint(hint, muted, mantle, false), w, mantle)
		}
		return title, nil
	}
	var pills []string
	selected := m.tab
	if selected == pending || selected == snoozed {
		selected = overview
	}
	for _, i := range navigationTabs {
		name, count := tabs[i], ""
		if i != workspace && i != overview && counts[i] > 0 {
			count = fmt.Sprintf(" %d", counts[i])
			if m.tab == i && (m.cur().input.Value() != "" || i == recent && m.historyRange != 0) {
				count = fmt.Sprintf(" %d/%d", len(m.list), counts[i])
			}
		}
		bg, fg := mantle, text
		if i != workspace && i != overview && counts[i] == 0 {
			fg = muted
		}
		if m.hoverTab == i+1 {
			fg = lavender
		}
		if selected == i {
			bg, fg = accents[i], crust
		}
		left, right := "", ""
		if !m.plain && m.framed() {
			if selected == i {
				left = paint("", bg, mantle, false)
				right = paint("", bg, mantle, false)
			} else {
				left = paint(" ", text, mantle, false)
				right = left
			}
		}
		icon, ink, countInk := "", accents[i], muted
		if w >= 110 {
			if i == active && m.orbitSymbols {
				icon = m.icon("agents")
			} else {
				icon = m.icon(symbols[i])
			}
		}
		if selected == i {
			ink, countInk = crust, crust
		}
		label := paint(" "+icon, ink, bg, false) + paint(name, fg, bg, i == selected) + paint(count+" ", countInk, bg, i == selected)
		if i == overview && counts[pending] > 0 {
			right += paint("●", peach, mantle, true)
		}
		pills = append(pills, left+label+right)
	}
	gap := 2
	if m.tabsY() == 1 {
		gap = 1
	}
	nav := strings.Join(pills, paint(strings.Repeat(" ", gap), text, mantle, false))

	x := 0
	if m.tabsY() == 1 {
		working, _ := m.stats()
		logo := m.wordmark(working, counts[pending]) + paint("  │  ", edge, mantle, false)
		x = l.Width(logo)
		nav = logo + nav
	}
	if !m.framed() {
		x = l.Width("◉ ORBIT  ")
	}
	if !m.framed() && l.Width(nav)+x > w {
		for i, t := range navigationTabs {
			if t == selected {
				return pills[i] + paint("   Tab ›", muted, mantle, false), nil
			}
		}
	}
	var hits []tabHit
	for i, p := range pills {
		end := x + l.Width(p)
		hits = append(hits, tabHit{navigationTabs[i], x, end})
		x = end + gap
	}
	return nav, hits
}
