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

var accents = [tabCount]string{"#b4befe", peach, blue, green, sapphire, "#94e2d5"}
var symbols = [tabCount]string{"󰆍", "󱐋", "󰚩", "󰋚", "󰕮", ""}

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

func (m *model) pullNavGap() int {
	if m.tab == pulls && m.h >= 22 {
		return 1
	}
	return 0
}

func (m *model) pullNavY() int { return m.searchY() + 1 + m.pullNavGap() }

// The PR controls share the left column with the list in split view.
func (m *model) pullNavWidth() int {
	if m.tab == pulls && m.framed() && len(m.list) > 0 && m.preview && m.leftWidth() > 0 {
		return m.leftWidth()
	}
	return m.innerWidth()
}

func (m *model) panelLift() int {
	if m.tab != pulls || m.pullNavWidth() == m.innerWidth() {
		return 0
	}
	return m.bodyY() - m.standardBodyY()
}

func (m *model) panelHeight() int { return m.bodyHeight() + m.panelLift() }

func (m *model) bodyY() int {
	if m.tab == pulls {
		if m.showCleanupSummary() {
			return m.pullNavY() + 3
		}
		return m.pullNavY() + 1 + m.pullNavGap()
	}
	return m.standardBodyY()
}
func (m *model) standardBodyY() int {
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
	spaced               bool
}

func (m *model) listLayout() listLayout {
	l := listLayout{cards: m.cardCount(), height: m.rowHeight(), limit: m.bodyHeight()}
	if m.tab == overview || m.tab == pulls {
		l.grouped = m.list
		l.spaced = m.tab == pulls && l.height == 2 && l.limit >= 8
	}
	return l
}

func (l listLayout) span(i int) int {
	if i >= l.cards || len(l.grouped) > 0 && l.grouped[i].folded {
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
		if l.spaced && i < end && l.grouped[i].section != l.grouped[i+1].section {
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
	heading, gap     bool
}

func (m *model) slots() []listSlot {
	l := m.listLayout()
	var slots []listSlot
	top := m.cur().top
	y := 0
	for i := top; i < len(m.list); i++ {
		gap := l.spaced && i > top && l.grouped[i].section != l.grouped[i-1].section
		if gap {
			y++
		}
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
		slots = append(slots, listSlot{i, y, h, heading, gap})
		y += h
	}
	return slots
}

// Agent cards already end in a spacer. Use it for a continuation hint
// when there isn't another free line. Compact lists use the search range.
type agentHint struct {
	text         string
	x, y, target int
}

func (m *model) agentHints(slots []listSlot, width int) []agentHint {
	if m.tab != active || len(slots) == 0 || slots[0].height == 1 || width < 1 {
		return nil
	}
	first, last := slots[0], slots[len(slots)-1]
	y := min(last.y+last.height, m.bodyHeight()-1)
	var hints []agentHint
	if first.index > 0 {
		hints = append(hints, agentHint{text: fmt.Sprintf("↑ %d above", first.index), target: first.index - 1, y: y})
	}
	if n := len(m.list) - last.index - 1; n > 0 {
		hints = append(hints, agentHint{text: fmt.Sprintf("↓ %d more", n), target: last.index + 1, y: y})
	}
	if len(hints) == 0 {
		return nil
	}
	size := 4 * (len(hints) - 1)
	for _, hint := range hints {
		size += l.Width(hint.text) + 2
	}
	if size > width {
		return nil
	}
	x := (width - size) / 2
	for i := range hints {
		hints[i].x = x
		x += l.Width(hints[i].text) + 6
	}
	return hints
}

func (m *model) rowHeight() int {
	if m.tab == pulls && !m.compact && m.bodyHeight() >= 5 {
		return 2
	}
	if m.tab == pulls || m.tab == recent || m.tab == overview || m.compact || m.tab == workspace || m.w < 80 || m.h < 14 {
		return 1
	}
	// Keep agent titles, notes and borders aligned as items come and go.
	if m.tab == active {
		return 5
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

func (m *model) agentIcon(p pane) string {
	switch p.agent {
	case "Codex":
		return m.icon("󰚩")
	case "Claude":
		return m.icon("✳")
	}
	return m.icon("󰆍")
}

func (m *model) identity(p pane) string {
	return m.agentIcon(p) + p.agent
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
	case "Input":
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

	}
	stamp := m.elapsed(at)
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
	blank := fill("", w, mantle)
	bottom := blank
	if m.tab == pulls {
		bottom, _ = m.pullNavigation(m.pullNavWidth())
	} else if !m.framed() {
		bottom = paint(strings.Repeat("─", w), edge, mantle, false)
	}
	var below []string
	if m.pullNavGap() > 0 {
		below = []string{blank, bottom, blank}
	} else if m.bodyY() > m.searchY()+1 {
		below = []string{bottom}
	}
	if m.showCleanupSummary() {
		bar, _ := m.cleanupBar(m.pullNavWidth())
		below = append(below, bar)
	}
	if !m.framed() {
		return append([]string{fill(logo+paint("  ", text, mantle, false)+nav, w, mantle), search}, below...)
	}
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
	return append(lines, below...)
}

func (m *model) finish(lines []string, hints string) string {
	w := m.innerWidth()
	footer := ""
	for _, item := range strings.Split(strings.TrimSpace(hints), "  ") {
		key, name, ok := strings.Cut(strings.TrimSpace(item), " ")
		if !ok || m.notice != "" || m.busy || m.err != nil || m.help {
			footer = paint(hints, green, mantle, false)
			break
		}
		part := m.pill(m.symbol(key), blue, surface, mantle) + paint(" "+name+"  ", text, mantle, false)
		if l.Width(footer+part) > w {
			break
		}
		footer += part
	}
	if run := m.trees.run; run != nil {
		footer = run.footer(w, m.trees.stopping)
	}
	if m.footerGap() > 0 {
		lines = append(lines, fill("", w, mantle))
	}
	lines = append(lines, paint(strings.Repeat("─", w), edge, mantle, false), fill(footer, w, mantle))
	if m.framed() {
		lines = m.frameLines(lines)
	}
	return strings.Join(lines, "\n")
}

func (m *model) frameLines(lines []string) []string {
	if m.squareFrameEnabled && m.orbitSymbols && !m.plain {
		return m.squareFrame(lines)
	}
	// Use terminal-drawn strokes so tall cells still meet at every join.
	// The corner tint spans twice as many columns as rows.
	rail := widgetBlend(mantle, edge, 0.72)
	corner := widgetBlend(edge, accents[m.tab], 0.32)
	if m.plain {
		rail, corner = edge, edge
	}
	shades := [4]string{corner, widgetBlend(corner, rail, .24), widgetBlend(corner, rail, .55), widgetBlend(corner, rail, .83)}
	var left, right [3]string
	for i, tone := range []string{shades[1], shades[3], rail} {
		left[i], right[i] = paint("│  ", tone, mantle, false), paint("  │", tone, mantle, false)
	}
	for i := range lines {
		j := min(i, len(lines)-1-i, 2)
		lines[i] = left[j] + lines[i] + right[j]
	}
	rule := paint(strings.Repeat("─", m.w-2*len(shades)), rail, mantle, false)
	for i := len(shades) - 1; i > 0; i-- {
		segment := paint("─", shades[i], mantle, false)
		rule = segment + rule + segment
	}
	frame := func(a, b string) string {
		return paint(a, corner, mantle, false) + rule + paint(b, corner, mantle, false)
	}
	lines = append([]string{frame("╭", "╮")}, lines...)
	lines = append(lines, frame("╰", "╯"))
	return lines
}

// Fade the corner highlight over nine columns or three tall rows.
// The optional font supplies edge-aligned strokes, including the corners.
func (m *model) squareFrame(lines []string) []string {
	const rail = "#474e6c"
	const reach = 9
	tint := func(d float64) string {
		u := max(0, min(1, (d-1)/(reach-1)))
		return widgetBlend("#83bafa", rail, u*u*(3-2*u))
	}
	var left, right [4]string
	for i := range left {
		tone := tint(2.5 + 3*float64(i))
		left[i] = paint("\ufdd6  ", tone, mantle, false)
		right[i] = paint("  \ufdd7", tone, mantle, false)
	}
	for i, line := range lines {
		j := min(i, len(lines)-1-i, len(left)-1)
		lines[i] = left[j] + line + right[j]
	}
	rule := func(a, stroke, b string) string {
		row := paint(strings.Repeat(stroke, m.w-2*reach), rail, mantle, false)
		for i := reach - 1; i > 0; i-- {
			segment := paint(stroke, tint(float64(i)), mantle, false)
			row = segment + row + segment
		}
		return paint(a, tint(0), mantle, false) + row + paint(b, tint(0), mantle, false)
	}
	lines = append([]string{rule("\ufdd0", "\ufdd4", "\ufdd1")}, lines...)
	return append(lines, rule("\ufdd2", "\ufdd5", "\ufdd3"))
}

func (m *model) navigation(w int, counts [tabCount]int) (string, []tabHit) {
	order := m.navTabs()
	if m.standalone && m.pr.provider == "" {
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
	if selected == pending {
		selected = overview
	}
	for _, i := range order {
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
				left, right = m.caps(bg, mantle)
			} else {
				left = paint(" ", text, mantle, false)
				right = left
			}
		}
		icon, ink, countInk := "", accents[i], muted
		if w >= 110 && !m.plain {
			glyph := symbols[i]
			if i == active && m.orbitSymbols {
				glyph = "agents"
			}
			icon = m.symbol(glyph) + " "
		}
		if selected == i {
			ink, countInk = crust, crust
		}
		label := paint(" "+icon, ink, bg, false) + paint(name, fg, bg, i == selected) + paint(count+" ", countInk, bg, i == selected)
		if i == overview && counts[pending] > 0 {
			label += paint("●", peach, bg, true)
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
		for i, t := range order {
			if t == selected {
				return pills[i] + paint("   Tab ›", muted, mantle, false), nil
			}
		}
	}
	var hits []tabHit
	for i, p := range pills {
		end := x + l.Width(p)
		hits = append(hits, tabHit{order[i], x, end})
		x = end + gap
	}
	return nav, hits
}
