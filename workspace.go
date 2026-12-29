package main

import (
	"fmt"
	"strings"
	"unicode/utf8"

	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/sahilm/fuzzy"
)

func (m *model) suggestion() string {
	q := m.cur().input.Value()
	if len(parseSearch(q).filters) > 0 || q == "" || len(m.list) == 0 {
		return ""
	}
	r := m.selected()
	for _, v := range []string{r.sname, r.wname, r.label, r.project, r.task, r.agent, r.command} {
		if len(v) > len(q) && strings.EqualFold(v[:len(q)], q) {
			return v[len(q):]
		}
	}
	return ""
}

// Paint matching runes together, preserving the original text and cell widths.
func (q searchQuery) highlight(s, fg, bg string, bold bool, field ...byte) string {
	if len(q.words) == 0 && len(q.filters) == 0 {
		return paint(s, fg, bg, bold)
	}
	lower := strings.ToLower(s)
	hits := make([]bool, len(lower))
	mark := func(word string, fuzzyWord bool) {
		if word == "" {
			return
		}
		if fuzzyWord && !strings.Contains(lower, word) {
			if matches := fuzzy.Find(word, []string{lower}); len(matches) > 0 {
				for _, i := range matches[0].MatchedIndexes {
					hits[i] = true
				}
			}
			return
		}
		for offset := 0; offset < len(lower); {
			i := strings.Index(lower[offset:], word)
			if i < 0 {
				break
			}
			start := offset + i
			for j := range word {
				hits[start+j] = true
			}
			offset = start + len(word)
		}
	}
	for _, word := range q.words {
		mark(word, q.fuzzy)
	}
	for _, f := range q.filters {
		if len(field) > 0 && f.prefix == field[0] {
			mark(f.value, false)
		}
	}
	var b strings.Builder
	start, offset := 0, 0
	matched := false
	flush := func(end int) {
		if end > start {
			if matched {
				b.WriteString(paint(s[start:end], peach, bg, true))
			} else {
				b.WriteString(paint(s[start:end], fg, bg, bold))
			}
		}
		start = end
	}
	for i := range s {
		if matched != hits[offset] {
			flush(i)
			matched = !matched
		}
		_, n := utf8.DecodeRuneInString(lower[offset:])
		offset += n
	}
	flush(len(s))
	return b.String()
}

func (m *model) rowSearch(p pane) searchQuery {
	return parseSearch(m.cur().input.Value()).forPane(p)
}

func (m *model) identityTitle(r row) string {
	if r.kind == session {
		return m.icon(sessionIcon) + r.sname
	}
	return m.icon("󰆍") + r.location()
}

// Keep both names visible in narrow cards and panels. Zero allows wrapping.
func (m *model) previewLocation(p pane, width int) string {
	prefix := m.icon(sessionIcon)
	session, window := safe(p.sname), safe(p.wname)
	divider := " / "
	if digit := m.windowDigit(p.index, p.current); digit != "" {
		divider += digit + "  "
	} else if p.index != "" {
		divider += m.icon("") + safe(p.index) + " "
	}
	if width > 0 {
		room := width - l.Width(prefix+divider)
		if room < 6 {
			return ansi.Truncate(session+" / "+window, width, "…")
		}
		session = ansi.Truncate(session, max(room/2, room-l.Width(window)), "…")
		window = ansi.Truncate(window, room-l.Width(session), "…")
	}
	return prefix + session + divider + window
}

func (r row) hasBadge() bool {
	return !r.hasChildren() && (r.claimed || r.running || r.state != "")
}

func (m *model) windowDigit(index string, current bool) string {
	if !m.orbitSymbols || m.plain || len(index) != 1 || index[0] < '1' || index[0] > '9' {
		return ""
	}
	base := 0xf51d2
	if current {
		base = 0xf51db
	}
	return string(rune(base + int(index[0]-'1')))
}

// Match Slate's outline and solid number blocks without moving the name column.
func (m *model) windowNumber(index string, current bool, width int, fg, bg string) string {
	if digit := m.windowDigit(index, current); digit != "" {
		if current {
			// Ghostty needs the following blank cell to render the full-size digit.
			const activeBG = "#563d39"
			return m.roundedRow(paint(digit+" ", peach, activeBG, false), activeBG, bg) + paint(strings.Repeat(" ", width), fg, bg, false)
		}
		index = digit
	} else if current {
		return paint(" "+padded(index, width)+" ● ", fg, bg, false)
	}
	return paint(" "+padded(index, width)+"   ", fg, bg, false)
}

func (m *model) tree(r row, w int, on bool, cols listColumns) string {
	query := m.rowSearch(r.pane)
	bg, fg := m.rowBackground(r), text
	if r.key == m.hoverKey {
		bg = tint(blue)
	}
	if on {
		fg = sapphire
	}
	glow := m.selectionStrength(r.key, on)
	if glow > 0 {
		bg = widgetBlend(bg, surface, glow)
	}
	collapsed := m.closed[r.key] && m.cur().input.Value() == ""
	countPrefix := m.disclosure(collapsed) + " "
	branch := "├─"
	if r.last {
		branch = "╰─"
	}
	leading, prefix, name, right := "", "", "", ""
	switch r.kind {
	case session:
		prefix, name = m.icon(sessionIcon), r.sname
		count := quantity(r.count, "window")
		if m.sessionLines != nil {
			count = padded(count, max(len(count), cols.sessionCount))
		}
		right = paint(countPrefix+count+" ", muted, bg, false)
	case window:
		leading = paint(" "+branch, fg, bg, false) + m.windowNumber(r.index, r.current, cols.index, fg, bg)
		if !r.single {
			right = paint(countPrefix+quantity(r.count, "pane")+" ", muted, bg, false)
			prefix += m.icon(" ")
		}
		name = r.wname
	case leaf:
		stem := " │  "
		if r.parentLast {
			stem = "    "
		}
		prefix = stem + branch + " " + padded(r.number, cols.number) + "  "
		name = first(r.label, r.command)
	}
	extra := ""
	if !r.hasChildren() {
		if r.hasBadge() {
			if r.agent == "Claude" {
				prefix += m.icon("✳")
			} else {
				prefix += m.icon("󰚩")
			}
			label, _, tone := m.badge(r.pane)
			if w < 54 {
				label = r.status()
			}
			agent, gap := r.agent, " "
			if w >= 52 {
				agent, gap = padded(agent, cols.agent), "  "
				label = padded(label, cols.status)
			}
			right = query.highlight("  "+agent+gap, muted, bg, false, '@') + query.highlight(label+" ", tone, bg, on || r.status() != "Idle", '#')
			if !m.compact && w >= 56 {
				extra = first(projectName(r.project), r.task, r.activity)
			}
		} else {
			prefix += m.icon("󰆍")
			if r.single && r.command != name {
				right = query.highlight(first(r.label, r.command)+" ", muted, bg, false)
			}
		}
	}
	var nameField byte
	if r.kind == session {
		nameField = '/'
	}
	left := leading + paint(prefix, fg, bg, false) + query.highlight(name, fg, bg, on || r.kind == session, nameField)
	if on && collapsed && r.hasChildren() {
		const hint = "   ·   Right to expand"
		if l.Width(left)+l.Width(right)+l.Width(hint)+2 <= w-2 {
			left += paint(hint, fg, bg, true)
		}
	}
	if extra != "" && extra != name {
		stop := cols.description
		if stop >= l.Width(leading+prefix)+4 && w-2-l.Width(right)-stop >= 14 {
			left = fill(left, stop, bg) + query.highlight("  ·  "+extra, muted, bg, false)
		}
	}
	if r.kind == session {
		if levels, ok := m.sessionLines[r.session]; ok && w-2-l.Width(left)-l.Width(right) >= 18 {
			right = m.sessionLine(levels, bg, glow) + paint("  ", muted, bg, false) + right
		}
		if gap := w - 2 - l.Width(left) - l.Width(right); gap >= 10 {
			left += paint("  "+strings.Repeat("─", gap-4)+"  ", edge, bg, false)
		}
	}
	line := pair(left, right, w-2, bg)
	if on && collapsed {
		return m.roundedRow(line, bg, mantle)
	}
	if glow > 0 && !m.plain {
		_, cap := m.caps(bg, mantle)
		return paint("▎", widgetBlend(mantle, "#89dceb", glow), bg, false) + line + cap
	}
	if on || r.key == m.hoverKey {
		return m.roundedRow(line, bg, mantle)
	}
	space := paint(" ", fg, bg, false)
	return space + line + space
}

func quantity(n int, word string) string {
	if n != 1 {
		word += "s"
	}
	return fmt.Sprintf("%d %s", n, word)
}

func (m *model) workspaceDetails(r row, w, h int) []string {
	var lines []string
	add := func(s, fg string, bold bool) { lines = append(lines, fill(paint("  "+s, fg, mantle, bold), w, mantle)) }
	var panes, windows []pane
	var projects []string
	seen := map[string]bool{}
	working, idle, waiting, total := 0, 0, 0, 0
	for _, p := range m.ps {
		if p.session != r.session || (r.kind == window && p.window != r.window) {
			continue
		}
		panes = append(panes, p)
		if len(windows) == 0 || windows[len(windows)-1].window != p.window {
			windows = append(windows, p)
		}
		if p.claimed || p.running {
			total++
			switch p.status() {
			case "Working":
				working++
			case "Idle":
				idle++
			}
		}
		if p.waiting() {
			waiting++
		}
		if p.project != "" && !seen[p.project] {
			seen[p.project] = true
			projects = append(projects, p.project)
		}
	}
	summary := quantity(len(panes), "pane")
	if !m.standalone {
		summary += "  ·  " + quantity(total, "agent")
	}
	if r.kind == session {
		summary = quantity(len(windows), "window") + "  ·  " + summary
	}
	add(summary, lavender, true)
	if r.kind == window {
		lines = append(lines, m.windowMap(r, w, h)...)
		for _, p := range panes {
			marker := "  "
			if p.focused {
				marker = "● "
			}
			add(marker+p.number+"  "+first(p.label, p.command)+"  "+first(p.task, p.activity), text, p.focused)
		}
		return lines
	}
	if total > 0 {
		add(fmt.Sprintf("%s %d working   %s %d idle   %s %d waiting", m.workingGlyph(), working, m.symbol("○"), idle, m.symbol("◆"), waiting), muted, false)
		size := min(28, w-12)
		n := (working*size + total/2) / total
		bar := paint("  "+strings.Repeat("━", n), sapphire, mantle, false)
		if n > 0 && !m.static && m.frame%8 < 4 {
			bar = paint("  "+strings.Repeat("━", n-1), sapphire, mantle, false) + paint("━", lavender, mantle, true)
		}
		lines = append(lines, fill(bar+paint(strings.Repeat("━", size-n), edge, mantle, false)+paint(fmt.Sprintf("  %d%%", working*100/total), sapphire, mantle, false), w, mantle))
	}
	if working > 0 {
		add("", text, false)
		add("Working now", sapphire, true)
		for _, p := range panes {
			if p.status() == "Working" {
				add(m.identity(p)+" · "+p.wname+"   "+first(p.task, p.activity), text, false)
			}
		}
	}
	if len(projects) > 0 {
		add("", text, false)
		add("Projects", green, true)
		for _, project := range projects {
			add(projectName(project), text, false)
		}
	}
	add("", text, false)
	add("Windows", mauve, true)
	cols := min(3, max(1, (w-4)/18))
	cell := (w - 4) / cols
	for i := 0; i < len(windows); i += cols {
		line := paint("  ", text, mantle, false)
		for _, p := range windows[i:min(i+cols, len(windows))] {
			fg := text
			if p.current {
				fg = sapphire
			}
			prefix := p.index + " "
			if digit := m.windowDigit(p.index, p.current); digit != "" {
				// Reserve a second cell for Ghostty's full-width glyph.
				prefix = digit + "  "
			}
			line += fill(paint(ansi.Truncate(prefix+p.wname, cell-1, "…"), fg, mantle, p.current), cell, mantle)
		}
		lines = append(lines, fill(line, w, mantle))
	}
	return lines
}
